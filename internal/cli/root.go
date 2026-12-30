// Package cli defines omega's command-line interface.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"golang.org/x/term"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/customsteps"
	"github.com/lcajigasm/omega/internal/demo"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/scheduler"
	"github.com/lcajigasm/omega/internal/secrets"
	"github.com/lcajigasm/omega/internal/steps"
	"github.com/lcajigasm/omega/internal/sudo"
	"github.com/lcajigasm/omega/internal/ui"
)

// maxTurnsFlag records --max-turns, including an explicit 0 (no limit).
type maxTurnsFlag struct{ f *runFlags }

func (m *maxTurnsFlag) String() string {
	if m.f == nil {
		return "0"
	}
	return strconv.Itoa(m.f.maxTurns)
}
func (m *maxTurnsFlag) Type() string { return "int" }
func (m *maxTurnsFlag) Set(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	if n < 0 {
		return fmt.Errorf("%s", i18n.T("err.negative", "--max-turns"))
	}
	m.f.maxTurns = n
	m.f.maxTurnsSet = true
	return nil
}

// Guided stages copy the command context along with their options.
func (f runFlags) context() context.Context {
	if f.ctx != nil {
		return f.ctx
	}
	return context.Background()
}

func (f runFlags) stopped() bool { return f.context().Err() != nil }

type runFlags struct {
	observations *observations
	reviewers    []string
	ctx          context.Context
	provider     string
	model        string
	effort       string
	yes          bool
	noTUI        bool
	dryRun       bool
	sudo         bool
	prompt       string
	once         bool
	stage        bool // a stage of the guided run: it ends when the model does
	unattended   bool // omega full --unattended: nobody answers anything
	ultra        bool // a stage of omega ultra: deeper, on stronger models, every change asked
	// audit is the plan of omega ultra's audit: the stage changes nothing
	// and puts every change it recommends in it.
	audit          *agent.Plan
	demo           bool
	auto           bool
	noAI           bool
	json           bool
	format         string
	quiet          bool
	verbose        bool
	debug          bool
	failOnWarning  bool
	failOnOutdated bool
	failOnCritical bool
	maxCost        float64
	// maxTurns is the --max-turns value. maxTurnsSet is true when the flag
	// was given (including --max-turns 0 for no limit).
	maxTurns    int
	maxTurnsSet bool
	// share is what the stages of one guided or unattended run hand on to
	// each other; nil for a task on its own.
	share *stageShare
}

// stageShare is what the stages of one run share: the read-only results
// they measured and what each one concluded.
type stageShare struct {
	cache *agent.ResultCache
	mu    sync.Mutex
	notes []agent.StageNote
}

func newStageShare() *stageShare { return &stageShare{cache: agent.NewResultCache()} }

// add keeps what a stage concluded for the stages after it.
func (s *stageShare) add(task, text string, failed bool) {
	if s == nil || strings.TrimSpace(text) == "" {
		return
	}
	s.mu.Lock()
	s.notes = append(s.notes, agent.StageNote{Task: task, Text: text, Failed: failed})
	s.mu.Unlock()
}

// prompt is what the next stage is told about the ones before it.
func (s *stageShare) prompt() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return agent.EarlierStagesPrompt(s.notes)
}

// changed says something outside the sessions may have changed the
// machine: nothing measured before is served again.
func (s *stageShare) changed() {
	if s != nil {
		s.cache.Clear()
	}
}

// resultCache is the cache the stages share; nil outside a run of stages.
func (s *stageShare) resultCache() *agent.ResultCache {
	if s == nil {
		return nil
	}
	return s.cache
}

// version is set by Execute for the TUI header.
var version string

// Init prepares the process for running sessions: the version shown to the
// user, the PATH, the withheld API key variables and the language. Execute
// calls it; the desktop app calls it on its own.
func Init(v string) {
	version = v
	runner.ExtendPath()
	withholdProviderKeys()
	// The language must be known before the commands' help text is built.
	if cfg, err := config.Load(); err == nil {
		i18n.Init(cfg.Language)
	} else {
		i18n.Init("")
	}
	// The user's own steps. One that cannot be used is said at once, on
	// stderr: left out in silence it would look installed and never run.
	// `omega doctor` and `omega config check` list the same lines.
	custom, problems := customsteps.Load()
	for _, s := range custom {
		steps.Register(s)
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, "omega:", p)
	}
}

// Execute runs the root command.
func Execute(v string) error {
	if len(os.Args) > 1 && os.Args[1] == "local" {
		version = v
		i18n.Init("")
	} else {
		Init(v)
	}
	f := runFlags{observations: &observations{}}
	root := newRoot(&f)
	// A unique start of a command is enough: omega doc, omega mac perm.
	cobra.EnablePrefixMatching = true
	root.SetArgs(expandShortcut(root, os.Args[1:]))
	ctx, stop := signalContext()
	defer stop()
	// Restore normal signal handling for a second interrupt during shutdown.
	context.AfterFunc(ctx, stop)
	started := time.Now()
	cmd, err := root.ExecuteContextC(ctx)
	err = usageOf(err)
	if ctx.Err() != nil {
		err = exitCode(agent.ExitCancelled)
	}
	if cmd != nil && cmd.Name() != "local" {
		recordLocalHistory(cmd.Name(), started, err, f.observations)
	}
	if config.Scheduled() && cmd != nil && scheduler.ValidTask(cmd.Name()) {
		if saveErr := recordScheduledRun(cmd.Name(), started, err); saveErr != nil {
			fmt.Fprintln(os.Stderr, i18n.T("schedule.save_error", saveErr))
		}
	}
	return err
}

// flagGroupErr is cobra's error for options that cannot go together.
var flagGroupErr = regexp.MustCompile(`if any flags in the group \[([^\]]*)\] are set none of the others can be`)

// usageOf turns the errors cobra makes outside the flag and argument
// checks (options that exclude each other) into usage errors.
func usageOf(err error) error {
	if err == nil {
		return nil
	}
	if m := flagGroupErr.FindStringSubmatch(err.Error()); m != nil {
		return usageErr(nil, i18n.T("err.flags_together", "--"+strings.ReplaceAll(m[1], " ", ", --")))
	}
	return err
}

// newRoot builds the command tree. The documentation test walks it too.
func newRoot(f *runFlags) *cobra.Command {
	root := &cobra.Command{
		Use:           "omega [" + i18n.T("help.task_word") + "]",
		Short:         i18n.T("cli.short"),
		Example:       "  omega local\n  omega analyze --no-ai\n  omega quick --dry-run --no-ai\n  omega full --help\n  omega ultra --help",
		Long:          i18n.T("cli.long") + "\n\n" + i18n.T("cli.exit_codes"),
		Version:       version,
		Args:          cobra.ArbitraryArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		// No ValidArgs: the tasks are commands of their own, and complete
		// as commands, once, with their help line.
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			f.ctx = cmd.Context()
			if cmd.CommandPath() == "omega local" {
				return nil
			}
			if err := validateMaintenanceConfig(cmd); err != nil {
				return err
			}
			// --scheduled is what the job `omega schedule install` writes
			// says it is: the same as OMEGA_SCHEDULED=1, which a Windows
			// task cannot set.
			scheduled, _ := cmd.Flags().GetBool(strings.TrimPrefix(scheduler.FlagScheduled, "--"))
			// A Windows task written by an older omega runs without the
			// flag: its exact command line still says it is the job, and
			// the task is brought up to date (once per machine).
			if scheduler.IsLegacyRun(os.Args) {
				scheduled = true
			}
			if _, err := scheduler.UpgradeTask(); err != nil {
				fmt.Fprintln(os.Stderr, "omega:", err)
			}
			if scheduled {
				config.SetScheduled(true)
				// The job's own log grows every week: it is cut here.
				if err := scheduledAdmission(cmd.Context(), cmd.Name(), time.Now()); err != nil {
					return err
				}
				scheduler.RotateLogs()
			}
			// --debug enables debug-level logging to stderr.
			if f.debug {
				initLogger(os.Stderr, slog.LevelDebug)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			task, prompt, err := interpret(cmd.Root(), args)
			if err != nil {
				return err
			}
			run := *f
			if prompt != "" && run.prompt == "" {
				run.prompt = prompt
			}
			return runTask(task, run)
		},
	}
	bindRunFlags(root.Flags(), f)
	root.PersistentFlags().Bool(strings.TrimPrefix(scheduler.FlagScheduled, "--"), false, "run as the scheduled job does (OMEGA_SCHEDULED=1)")
	_ = root.PersistentFlags().MarkHidden(strings.TrimPrefix(scheduler.FlagScheduled, "--"))

	updateCmd := taskCmd(f, agent.TaskUpdate)
	updateCmd.AddCommand(updateAppsCmd())
	root.AddCommand(
		fullCmd(), ultraCmd(), magicCmd(), careCmd(f), quickCmd(f), customCmd(), fixCmd(f), setupCmd(), group(authCmd()), modelCmd(), modelsCmd(),
		updateCmd, taskCmd(f, agent.TaskClean), taskCmd(f, agent.TaskAnalyze),
		taskCmd(f, agent.TaskHealth), taskCmd(f, agent.TaskTune), historyCmd(),
		dockerCmd(), macCmd(), devCmd(), menuCmd(), group(configCmd()), group(policyCmd()), stepsCmd(), teachingCmd(), group(costCmd()), notesCmd(), pendingCmd(),
		localCmd(), diagnosticCmd(), trashCmd(), logsCmd(), doctorCmd(), group(netCmd()), group(auditCmd()), privacyCmd(), group(gitCmd()), group(diskCmd()),
		optimizeCmd(), uninstallCmd(), skillsCmd(), agentsCmd(), assistCmd(), mcpCmd(), docsCmd(root), group(scheduleCmd()), rollbackCmd(), exportCmd(), bootstrapCmd(), shellCmd(), telemetryCmd(), rescueCmd(),
		completionGroup(completionCmd(root)), manCmd(root), restoreCmd(), purgeCmd(), planCmd(), migrateCmd(),
	)
	groupCommands(root)
	finishTree(root)
	registerCompletions(root)
	return root
}

// commandGroups sorts the commands of `omega --help` by what they are for,
// so the list reads as a map rather than an alphabet.
var commandGroups = []struct {
	id, title string
	names     []string
}{
	{"run", "help.g.run", []string{"full", "ultra", "magic", "care", "quick", "update", "clean", "analyze", "health", "tune", "custom", "fix", "menu", "shell", "schedule", "rollback", "restore", "purge", "plan"}},
	{"tools", "help.g.tools", []string{"assist", "agents", "skills", "dev", "docker", "mac", "uninstall", "optimize"}},
	{"system", "help.g.system", []string{"local", "diagnostic", "trash", "disk", "net", "git", "audit", "privacy"}},
	{"setup", "help.g.setup", []string{"setup", "auth", "model", "models", "config", "policy", "steps", "history", "notes", "pending", "logs", "doctor", "export", "bootstrap", "migrate"}},
	{"help", "help.g.help", []string{"docs", "man", "mcp", "completion", "help", "teaching", "cost", "telemetry", "rescue"}},
}

func groupCommands(root *cobra.Command) {
	group := map[string]string{}
	for _, g := range commandGroups {
		root.AddGroup(&cobra.Group{ID: g.id, Title: i18n.T(g.title)})
		for _, n := range g.names {
			group[n] = g.id
		}
	}
	root.SetCompletionCommandGroupID("help")
	for _, c := range root.Commands() {
		if id, ok := group[c.Name()]; ok {
			c.GroupID = id
		}
	}
}

// group finishes a command that only holds subcommands. On its own it shows
// its help; with a word that is not one of its subcommands it is an error.
// Without this cobra prints the help for `omega schedule instal` too and
// exits 0, and a script takes that for success.
// completionGroup is group() for `omega completion`, which also answers
// `omega completion completion <shell>`. That is how the Homebrew formula
// asks for the scripts (generate_completions_from_executable with "completion"
// and the cobra format adds "completion <shell>" again). v0.25.0 printed the
// help there, which brew installed as the completion scripts; v0.26.0 made it
// an error, and `brew upgrade omega` failed. The formula in
// lcajigasm/homebrew-tap is written by that tap, so omega takes both forms.
func completionGroup(c *cobra.Command) *cobra.Command {
	group(c)
	c.Args = cobra.ArbitraryArgs
	c.RunE = func(cmd *cobra.Command, args []string) error {
		switch {
		case len(args) == 0:
			return cmd.Help()
		case len(args) == 2 && args[0] == "completion":
			for _, sub := range cmd.Commands() {
				if sub.Name() == args[1] && sub.Name() != "install" {
					return sub.RunE(sub, nil)
				}
			}
		}
		return unknownWord(cmd, strings.Join(args, " "))
	}
	return c
}

func group(c *cobra.Command) *cobra.Command {
	c.Args = cobra.ArbitraryArgs
	c.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			return unknownWord(cmd, args[0])
		}
		return cmd.Help()
	}
	return c
}

// taskWords are other words for the tasks, in the five interface languages:
// what someone types before reading the help.
var taskWords = map[string]string{
	"maintain": agent.TaskFull, "maintenance": agent.TaskFull, "run": agent.TaskFull,
	"completo": agent.TaskFull, "mantenimiento": agent.TaskFull, "tout": agent.TaskFull, "alles": agent.TaskFull, "tudo": agent.TaskFull,
	"easy": agent.TaskQuick, "rapido": agent.TaskQuick, "facil": agent.TaskQuick,
	"upgrade": agent.TaskUpdate, "updates": agent.TaskUpdate, "actualizar": agent.TaskUpdate, "actualiza": agent.TaskUpdate,
	"aktualisieren": agent.TaskUpdate, "atualizar": agent.TaskUpdate,
	"cleanup": agent.TaskClean, "clear": agent.TaskClean, "limpiar": agent.TaskClean, "limpia": agent.TaskClean, "limpieza": agent.TaskClean,
	"nettoyer": agent.TaskClean, "limpar": agent.TaskClean,
	"analyse": agent.TaskAnalyze, "analysis": agent.TaskAnalyze, "report": agent.TaskAnalyze,
	"analizar": agent.TaskAnalyze, "analiza": agent.TaskAnalyze, "informe": agent.TaskAnalyze,
	"analyser": agent.TaskAnalyze, "analysieren": agent.TaskAnalyze, "analisar": agent.TaskAnalyze,
	"repair": agent.TaskFix, "reparar": agent.TaskFix, "arreglar": agent.TaskFix, "reparieren": agent.TaskFix,
	"security": agent.TaskHealth, "checkup": agent.TaskHealth, "salud": agent.TaskHealth, "seguridad": agent.TaskHealth,
	"santé": agent.TaskHealth, "gesundheit": agent.TaskHealth, "saúde": agent.TaskHealth,
	// "optimize" is the real command (omega optimize); keep language aliases only.
	"optimise": agent.TaskTune, "optimizar": agent.TaskTune, "ajustar": agent.TaskTune, "optimiser": agent.TaskTune, "otimizar": agent.TaskTune,
}

// shortcuts are words that stand for a longer command line: the commands
// people reach for at the top level although they live under another one.
var shortcuts = map[string][]string{
	"permissions": {"mac", "permissions"}, "perms": {"mac", "permissions"}, "permisos": {"mac", "permissions"},
	"apps": {"mac", "apps"}, "undo": {"mac", "undo"}, "deshacer": {"mac", "undo"},
	"login": {"mac", "login"}, "shortcuts": {"mac", "shortcuts"}, "atajos": {"mac", "shortcuts"},
	"dock": {"mac", "dock"}, "menubar": {"mac", "menubar"}, "background": {"mac", "background"},
	"install": {"dev", "install"}, "instalar": {"dev", "install"}, "activate": {"dev", "activate"},
	"historial": {"history"}, "log": {"logs"}, "runs": {"logs"},
	"settings": {"config", "show"}, "ajustes": {"config", "show"}, "configuracion": {"config", "show"},
	"key": {"auth", "status"}, "keys": {"auth", "status"}, "claves": {"auth", "status"},
	"version": {"--version"}, "ayuda": {"--help"},
	"start": {"menu"}, "ui": {"menu"}, "inicio": {"menu"}, "menú": {"menu"},
	// A bare "status" or "check" gets the check that costs nothing.
	"diagnose": {"doctor"}, "status": {"doctor"}, "check": {"doctor"}, "estado": {"doctor"}, "ranking": {"models"}, "modelos": {"models"},
	"memory": {"notes"}, "notas": {"notes"}, "pendientes": {"pending"}, "pasos": {"steps"}, "wizard": {"setup"}, "configure": {"setup"}, "init": {"setup"},
	"unattended": {"full", "--unattended"}, "desatendido": {"full", "--unattended"}, "autopilot": {"full", "--unattended"},
	"magia": {"magic"},
	"cron":  {"schedule"}, "daemon": {"schedule"},
}

// expandShortcut rewrites a command line whose first word is a shortcut.
// A word that is a real command or a task is left alone.
func expandShortcut(root *cobra.Command, args []string) []string {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return args
	}
	word := strings.ToLower(args[0])
	// Only an exact command name wins over a shortcut: "dock" is the Dock,
	// not the start of "docker".
	for _, c := range root.Commands() {
		if c.Name() == word || c.HasAlias(word) {
			return args
		}
	}
	if slices.Contains(rootTasks, word) {
		return args
	}
	if to, ok := shortcuts[word]; ok {
		return append(append([]string(nil), to...), args[1:]...)
	}
	return args
}

// taskFor resolves a word to a task: its name, another word for it, or the
// start of one when only one task starts that way.
func taskFor(word string) (string, bool) {
	word = strings.ToLower(word)
	for _, t := range rootTasks {
		if t == word {
			return t, true
		}
	}
	if t, ok := taskWords[word]; ok {
		return t, true
	}
	match := ""
	for _, t := range rootTasks {
		if len(word) >= 2 && strings.HasPrefix(t, word) {
			if match != "" {
				return "", false
			}
			match = t
		}
	}
	return match, match != ""
}

// rootTasks are the tasks `omega <task>` starts.
var rootTasks = []string{agent.TaskFull, agent.TaskQuick, agent.TaskUpdate, agent.TaskClean, agent.TaskAnalyze, agent.TaskHealth, agent.TaskFix, agent.TaskTune}

// editDistance is the Levenshtein distance between two words.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

// suggest names the commands and tasks closest to a word nobody recognised.
func suggest(root *cobra.Command, word string) []string {
	word = strings.ToLower(word)
	var names []string
	for _, c := range root.Commands() {
		if !c.Hidden && c.Name() != "help" && c.Name() != "completion" {
			names = append(names, c.Name())
		}
	}
	names = append(names, rootTasks...)
	var out []string
	slices.Sort(names)
	names = slices.Compact(names) // a task is also a command
	for _, n := range names {
		// One slip in a short word, two in a longer one; or the word is part
		// of the name.
		slips := 2
		if len(word) <= 4 {
			slips = 1
		}
		if editDistance(word, n) <= slips || (len(word) >= 3 && strings.Contains(n, word)) {
			out = append(out, "omega "+n)
		}
	}
	return out
}

// interpret reads the words after `omega` that are not a command: a task,
// or a request in the user's own words. A sentence (three words or more, or
// one quoted argument with spaces) goes to the agent as it is; one or two
// words nobody recognises are an error that says what to try.
func interpret(root *cobra.Command, args []string) (task, prompt string, err error) {
	if len(args) == 0 {
		return agent.TaskFull, "", nil
	}
	if len(args) == 1 {
		if t, ok := taskFor(args[0]); ok {
			return t, "", nil
		}
	}
	if text := strings.Join(args, " "); len(strings.Fields(text)) >= 3 {
		return "", text, nil
	}
	// The words "update omega" are for a command this omega lacks, not for
	// a slip of the fingers: with a close name, only that name is offered.
	msg := i18n.T("err.unknown_command", strings.Join(args, " "), version)
	if s := suggest(root, args[0]); len(s) > 0 {
		msg = i18n.T("err.unknown_word", strings.Join(args, " ")) + " " + i18n.T("err.did_you_mean", strings.Join(s, ", "))
	}
	return "", "", usageErr(root, msg+" "+i18n.T("err.ask_words"))
}

// bindRunFlags registers the flags of a task: those of an agent run and
// those of a run without the AI.
func bindRunFlags(pf *pflag.FlagSet, f *runFlags) {
	bindAgentFlags(pf, f)
	bindNoAIFlags(pf, f)
}

// bindAgentFlags registers the flags of an agent run. The help shows them
// under their own heading; --yes and --dry-run serve both kinds of run and
// stay with the command's own options.
func bindAgentFlags(pf *pflag.FlagSet, f *runFlags) {
	pf.StringVar(&f.provider, "provider", "", i18n.T("flag.provider"))
	pf.StringVarP(&f.model, "model", "m", "", i18n.T("flag.model"))
	pf.StringVar(&f.effort, "effort", "", i18n.T("flag.effort"))
	pf.BoolVarP(&f.yes, "yes", "y", false, i18n.T("flag.yes"))
	pf.BoolVar(&f.noTUI, "no-tui", false, i18n.T("flag.no_tui"))
	pf.BoolVarP(&f.dryRun, "dry-run", "n", false, i18n.T("flag.dry_run"))
	sudoHelp := i18n.T("flag.sudo")
	if goos == "windows" {
		sudoHelp = i18n.T("winadmin.flag_sudo")
	}
	pf.BoolVar(&f.sudo, "sudo", false, sudoHelp)
	pf.StringVarP(&f.prompt, "prompt", "p", "", i18n.T("flag.prompt"))
	pf.BoolVar(&f.once, "once", false, i18n.T("flag.once"))
	pf.BoolVar(&f.auto, "auto", false, i18n.T("flag.auto"))
	pf.BoolVar(&f.demo, "demo", false, "scripted session with no API calls and no real commands (for screenshots)")
	_ = pf.MarkHidden("demo")
	pf.BoolVar(&f.debug, "debug", false, "print debug-level logs to stderr")
	_ = pf.MarkHidden("debug") // it does not print more than the regular output; use for tracing internal steps
	pf.Float64Var(&f.maxCost, "max-cost", 0.0, i18n.T("flag.max_cost"))
	pf.Var(&maxTurnsFlag{f: f}, "max-turns", i18n.T("flag.max_turns"))
	markGroup(pf, groupAI, "provider", "model", "effort", "no-tui", "sudo", "prompt", "once", "auto", "max-cost", "max-turns")
}

// bindNoAIFlags registers the flags that only mean something in a run
// without the AI.
func bindNoAIFlags(pf *pflag.FlagSet, f *runFlags) {
	pf.BoolVar(&f.noAI, "no-ai", false, i18n.T("flag.no_ai"))
	pf.BoolVar(&f.json, "json", false, i18n.T("flag.json_run"))
	pf.StringVar(&f.format, "format", "", i18n.T("flag.format"))
	pf.BoolVarP(&f.quiet, "quiet", "q", false, i18n.T("flag.quiet"))
	pf.BoolVarP(&f.verbose, "verbose", "v", false, i18n.T("flag.verbose"))
	pf.BoolVar(&f.failOnWarning, "fail-on-warning", false, i18n.T("flag.fail_warning"))
	pf.BoolVar(&f.failOnOutdated, "fail-on-outdated", false, i18n.T("flag.fail_outdated"))
	pf.BoolVar(&f.failOnCritical, "fail-on-critical", false, i18n.T("flag.fail_critical"))
	markGroup(pf, groupNoAI, "no-ai", "json", "format", "quiet", "verbose", "fail-on-warning", "fail-on-outdated", "fail-on-critical")
}

// noAIOnly lists the flags of a run without the AI that an agent run takes
// and does nothing with.
func (f runFlags) noAIOnly() []string {
	var out []string
	for name, set := range map[string]bool{"--verbose": f.verbose, "--quiet": f.quiet, "--format": f.format != "",
		"--fail-on-warning": f.failOnWarning, "--fail-on-outdated": f.failOnOutdated, "--fail-on-critical": f.failOnCritical} {
		if set {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// taskCommands are the tasks that became commands of their own; full,
// quick and fix were commands already.
var taskCommands = []string{agent.TaskUpdate, agent.TaskClean, agent.TaskAnalyze, agent.TaskHealth, agent.TaskTune}

// taskCmd is one of the tasks as a command of its own: `omega health
// --help` shows the help of the health check. The words after it are read
// as they always were: `omega update foo bar baz` is a request.
func taskCmd(f *runFlags, task string) *cobra.Command {
	c := &cobra.Command{
		Use:   task,
		Short: i18n.T("cmd.task." + task),
		Long:  i18n.T("cmd.task." + task + "_long"),
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			t, prompt := task, ""
			if len(args) > 0 {
				var err error
				if t, prompt, err = interpret(cmd.Root(), append([]string{task}, args...)); err != nil {
					return err
				}
			}
			run := *f
			if prompt != "" && run.prompt == "" {
				run.prompt = prompt
			}
			return runTask(t, run)
		},
	}
	bindRunFlags(c.Flags(), f)
	if task == agent.TaskAnalyze {
		c.Flags().StringSliceVar(&f.reviewers, "reviewer", nil, "Rank local findings with provider:model[@KEY_SLOT] (model ID, ~fast or ~smart, repeat up to four times)")
	}
	return c
}

var getKey = secrets.Get

// resolveProvider builds the provider and the model plan for a task.
func resolveProvider(cfg *config.Config, name, model, effort, task string) (llm.Provider, modelPlan, error) {
	if name == "" {
		name = cfg.Provider
	}
	info, ok := llm.Lookup(name)
	if !ok {
		return nil, modelPlan{}, fmt.Errorf("%s", i18n.T("err.unknown_provider", name, providerNames()))
	}
	if effort == "" {
		effort = cfg.Effort
	}
	p, perr := newProvider(cfg, info, effort)
	// The catalogue only decides the automatic choice, but it also carries
	// the prices, so it is loaded even when the model is fixed.
	loadModels(cfg, info, p, false)
	plan, err := planModel(cfg, info, model, task)
	if err != nil {
		return nil, plan, err
	}
	return p, plan, perr
}

// run is a task made ready to start: the provider, the model plan and the
// opening prompt. The terminal and the desktop app both start from one.
type run struct {
	cfg      *config.Config
	p        llm.Provider
	plan     modelPlan
	task     string
	prompt   string
	readOnly bool
	timeout  time.Duration
	f        runFlags
}

// prepareRun resolves everything a session needs before the agent exists.
func prepareRun(task string, f runFlags) (*run, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	prompt := f.prompt
	if prompt == "" {
		var ok bool
		prompt, ok = agent.TaskPrompts[task]
		if !ok {
			return nil, fmt.Errorf("%s", i18n.T("err.unknown_command", task, version))
		}
	} else {
		task = i18n.T("task.custom")
	}
	// The whole of omega ultra in one session (the desktop app) is ultra
	// whoever starts it.
	if task == agent.TaskUltra && f.prompt == "" {
		f.ultra, f.auto, f.yes = true, false, false
	}
	if !f.demo && f.prompt == "" {
		prompt += recentEvidence(cfg.Profile)
		if task == agent.TaskAnalyze {
			prompt += "\nBatch independent read-only checks in one turn. Rank actionable findings by impact, cite current evidence and uncertainty, and give a verification step. A failed check is not proof of a fault."
		}
	}
	if f.auto {
		prompt += agent.AutoSuffix
	}
	if f.stage && f.audit == nil {
		prompt += agent.StageSuffix
	}
	if f.unattended {
		prompt += agent.UnattendedSuffix
	}
	if f.ultra && !f.unattended {
		prompt += agent.UltraSuffix
		if f.effort == "" {
			f.effort = ultraEffort(cfg.Effort)
		}
	}
	if f.audit != nil {
		prompt += agent.AuditSuffix + f.audit.PromptSummary()
		// Deterministic facts before the model: stops re-diagnosing catalog
		// bugs and empty Docker/Mole loops that burned tokens on macOS.
		snap := agent.BuildSnapshot(f.context())
		if err := f.context().Err(); err != nil {
			return nil, err
		}
		prompt += agent.SnapshotSuffix(snap)
		if snap.TopgradeOK && snap.MoleOK && task == agent.TaskFix {
			// Fix stage with healthy backends: keep the model short.
			if !f.maxTurnsSet || f.maxTurns > 12 {
				f.maxTurns = 12
				f.maxTurnsSet = true
			}
		}
	}
	if f.stage && f.prompt == "" {
		prompt += f.share.prompt()
	}
	readOnly := f.dryRun || task == agent.TaskAnalyze || f.audit != nil

	planTask := task
	if f.prompt != "" {
		planTask = "custom"
	}
	var p llm.Provider
	var plan modelPlan
	if f.demo {
		p, plan = demo.Provider(), modelPlan{Model: "claude-haiku-5-5", Escalate: "claude-sonnet-5-5",
			Choices: []string{"claude-haiku-5-5", "claude-sonnet-5-5"}}
		if f.ultra && !f.unattended {
			// The scripted demo shows the models an ultra run would use.
			info, _ := llm.Lookup("anthropic")
			plan = ultraPlan(config.Default(), info, "", task)
		}
	} else if p, plan, err = resolveProvider(cfg, f.provider, f.model, f.effort, planTask); err != nil {
		return nil, err
	} else if f.ultra && !f.unattended {
		if info, ok := llm.Lookup(p.Name()); ok {
			plan = ultraPlan(cfg, info, f.model, task)
		}
	}
	timeout, parseErr := time.ParseDuration(cfg.Timeout)
	if parseErr != nil || timeout <= 0 {
		timeout = 45 * time.Minute
	}
	return &run{cfg: cfg, p: p, plan: plan, task: task, prompt: prompt, readOnly: readOnly, timeout: timeout, f: f}, nil
}

// resolveMaxTurns picks the turn budget: --max-turns wins (0 is no limit),
// then config max_turns, then FullMaxTurns for a single-session omega full
// or DefaultMaxTurns otherwise.
func resolveMaxTurns(f runFlags, cfg *config.Config, task string) int {
	if f.maxTurnsSet {
		return f.maxTurns
	}
	if cfg != nil && cfg.MaxTurns != nil {
		return *cfg.MaxTurns
	}
	if task == agent.TaskFull && !f.stage {
		return agent.FullMaxTurns
	}
	return agent.DefaultMaxTurns
}

// agent builds the agent for a prepared run. interactive says whether
// someone can answer follow-ups; demoInteractive is the same for --demo.
func (r *run) agent(interactive, demoInteractive bool, sudoPassword string) *agent.Agent {
	cfg, p := r.cfg, r.p
	opts := agent.Options{
		Model:        r.plan.Model,
		Escalate:     r.plan.Escalate,
		Approval:     cfg.Approval,
		AutoYes:      r.f.yes,
		ReadOnly:     r.readOnly,
		DryRun:       r.f.dryRun,
		Interactive:  interactive,
		Timeout:      r.timeout,
		Config:       cfg,
		SudoPassword: sudoPassword,
		Models: func() string {
			info, _ := llm.Lookup(p.Name())
			ctx, cancel := context.WithTimeout(r.f.context(), 20*time.Second)
			defer cancel()
			available, _ := p.Models(ctx)
			var b strings.Builder
			modelsReport(&b, cfg, info, available, "")
			return b.String()
		},
		Doctor: func() string {
			var b strings.Builder
			if err := runDoctor(&b); err != nil {
				b.WriteString(err.Error() + "\n")
			}
			return b.String()
		},
		MaxCost:    r.f.maxCost,
		MaxTurns:   resolveMaxTurns(r.f, r.cfg, r.task),
		OneShot:    r.f.stage,
		Unattended: r.f.unattended,
		Version:    version,
		Task:       r.task,
		Command:    runner.Scrub(secrets.Scrub(strings.Join(os.Args, " "))),
		Cache:      r.f.share.resultCache(),
		Ultra:      r.f.ultra && !r.f.unattended,
		Audit:      r.f.audit,
	}
	if r.f.observations != nil && !r.f.demo {
		opts.OnStep = r.f.observations.add
		opts.OnFinish = r.f.observations.finish
	}
	if opts.Ultra {
		// Every change is put to the person, whatever the approval policy
		// says and whatever was given on the command line.
		opts.Approval, opts.AutoYes = config.ApproveAll, false
		if !r.f.maxTurnsSet && r.cfg.MaxTurns == nil {
			if opts.Audit != nil {
				opts.MaxTurns = stageUltraTurns(r.task)
			} else {
				opts.MaxTurns = ultraTurns
			}
		}
	}
	if r.f.demo {
		opts.Provider = "anthropic"
		opts.Exec = demo.Exec
		opts.SkipDetect = true
		opts.Interactive = demoInteractive
	}
	return agent.New(p, opts)
}

// Seams the tests replace: how a hook runs and where notes about hooks go.
var (
	hookRun           = customsteps.RunHook
	hookOut io.Writer = os.Stdout
)

// runHook runs the commands a steps.d file configured for a hook. Under
// --dry-run it only says what they are: a hook is a command like any other.
func runHook(ctx context.Context, w io.Writer, name string, dryRun bool) error {
	if dryRun {
		for _, h := range customsteps.Hooks(name) {
			fmt.Fprintln(w, i18n.T("hook.would_run", name, h.Command))
		}
		return nil
	}
	return hookRun(ctx, name)
}

// withHooks runs a task between its pre_<task> and post_<task> hooks. A pre
// hook that fails stops the task before it starts, as a guard should. The
// post hook runs whatever happened, after on_error when the task failed; a
// hook that fails there is shown and makes the run fail. A request in the
// user's own words and the scripted demo are not tasks and have no hooks.
func withHooks(task string, f runFlags, run func() error) error {
	ctx := f.context()
	if err := ctx.Err(); err != nil {
		return err
	}
	if task == "" || f.prompt != "" || f.demo {
		return run()
	}
	// Notes about hooks stay out of a JSON answer and of a quiet run.
	w := hookOut
	switch {
	case f.wantsJSON():
		w = os.Stderr
	case f.quiet:
		w = io.Discard
	}
	hooked := func(name string) {
		// A hook is a command of the user's: what the stages measured
		// before it may no longer hold.
		if !f.dryRun && len(customsteps.Hooks(name)) > 0 {
			f.share.changed()
		}
	}
	hooked("pre_" + task)
	if err := runHook(ctx, w, "pre_"+task, f.dryRun); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err := run()
	after := []string{"post_" + task}
	if err != nil {
		after = []string{"on_error", "post_" + task}
	}
	for _, name := range after {
		if err := ctx.Err(); err != nil {
			return err
		}
		hooked(name)
		if hookErr := runHook(ctx, w, name, f.dryRun); hookErr != nil {
			fmt.Fprintln(os.Stderr, "omega:", hookErr)
			if err == nil {
				err = exitCode(1) // already shown
			}
		}
	}
	return err
}

func runTask(task string, f runFlags) error {
	if err := f.validateMode(); err != nil {
		return usageErr(nil, err.Error())
	}
	if len(f.reviewers) > 0 {
		if task != agent.TaskAnalyze || f.prompt != "" || f.noAI || f.demo || config.Scheduled() || f.maxCost != 0 || f.provider != "" || f.model != "" || f.quiet {
			return usageErr(nil, "--reviewer requires plain analyze without --no-ai, --demo, --quiet, --provider, --model or --max-cost")
		}
		return detTask(task, f)
	}
	if f.deterministic() {
		// The built-in steps change the machine outside any session.
		defer f.share.changed()
		return runDeterministic(task, f)
	}
	return withHooks(task, f, func() error { return runAgent(task, f) })
}

// runAgent is a task done by the model.
func runAgent(task string, f runFlags) error {
	r, err := prepareRun(task, f)
	if err != nil {
		// Without a key the routine tasks still have their built-in steps.
		// Any other error (a provider that does not exist, a configuration
		// that does not parse) is the user's to fix, not a reason to run
		// something else.
		if errors.Is(err, secrets.ErrNotFound) && f.prompt == "" && task != agent.TaskFull && hasDeterministic(task) {
			// Say so: the run that follows is not the one that was asked
			// for, and a scheduled job has no other way to show why.
			if !f.quiet {
				fmt.Fprintf(os.Stderr, "omega: %v\nomega: %s\n", err, i18n.T("det.no_key"))
			}
			defer f.share.changed() // the built-in steps change the machine
			return detTask(task, f)
		}
		return err
	}

	stdinTTY := term.IsTerminal(int(os.Stdin.Fd()))

	ctx, cancel := context.WithCancel(f.context())
	if ctx.Err() != nil {
		cancel()
		return ctx.Err()
	}
	defer cancel()

	sudoPassword := ""
	if err := preflightWindowsAdmin(f.sudo); err != nil {
		return err
	}
	if f.sudo && goos != "windows" && (!r.readOnly || f.audit != nil) && stdinTTY {
		if sudoPassword, err = askSudo(); err != nil {
			return err
		}
	}

	ag := r.agent(stdinTTY && !f.once, stdinTTY, sudoPassword)
	go ag.Run(ctx, r.prompt)

	if ui.Piloted() {
		// An unattended run has the screen: the session is one of its stages.
		ui.PilotSession(ctx, cancel, ag, ui.Header{Version: version, Provider: r.p.Name(), Model: r.plan.Model, Task: r.task})
	} else if !ui.WantTUI(f.noTUI) {
		// An unattended run answers nothing at the terminal, although the
		// user who started it may still be sitting there.
		ui.RunPlain(ctx, ag, os.Stdin, stdinTTY && !f.unattended)
	} else {
		err = ui.RunTUI(ctx, cancel, ag, ui.Header{Version: version, Provider: r.p.Name(), Model: r.plan.Model,
			Escalate: r.plan.Escalate, Models: r.plan.Choices, Task: r.task})
		cancel()
		// Drain so the agent goroutine can finish writing its log.
		for range ag.Events() {
		}
		if path := ag.LogPath(); path != "" && !ui.Hosted() {
			fmt.Println(i18n.T("run.log", path))
		}
	}
	if err != nil {
		return err
	}
	code := ag.ExitCode()
	if code != agent.ExitCancelled {
		// A stage hands what it concluded to the ones after it; one that
		// was stopped did not get to conclude anything.
		f.share.add(task, ag.Conclusion(), code != 0)
	}
	if code != 0 {
		return exitCode(code)
	}
	return nil
}

// exitCode is a finished run whose failure was already shown in the UI.
type exitCode int

func (e exitCode) Error() string { return "" }
func (e exitCode) ExitCode() int { return int(e) }

// sudoAsked is the password a guided run asked for once, before its
// interface took the terminal; every stage then uses it.
var sudoAsked string

// askSudo asks for the sudo password before the interface starts and checks
// it, so sudo prompts during the run are answered without interrupting.
func askSudo() (string, error) {
	if sudoAsked != "" {
		return sudoAsked, nil
	}
	fmt.Println(i18n.T("sudo.intro"))
	for i := 0; i < 3; i++ {
		pw, err := askSecret(i18n.T("sudo.prompt"))
		if err != nil || pw == "" {
			return "", fmt.Errorf("%s", i18n.T("sudo.cancelled"))
		}
		if sudo.Validate(pw) {
			return pw, nil
		}
		fmt.Println(i18n.T("sudo.wrong"))
	}
	return "", fmt.Errorf("%s", i18n.T("sudo.cancelled"))
}

func providerNames() string {
	names := make([]string, 0, len(llm.Providers))
	for _, p := range llm.Providers {
		names = append(names, p.Name)
	}
	return strings.Join(names, ", ")
}

// withholdProviderKeys keeps every provider's API key variable away from the
// commands omega runs. omega reads them itself, from its own environment.
func withholdProviderKeys() {
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, "OMEGA_") && strings.Contains(name, "_API_KEY_") {
			runner.Withhold(name)
		}
	}
	for _, name := range secrets.AllEnvVars() {
		runner.Withhold(name)
	}
}

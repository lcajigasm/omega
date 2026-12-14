package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/repl"
)

func shellCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "shell",
		Short: i18n.T("cmd.shell"),
		Long:  i18n.T("cmd.shell_long"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r := repl.New(os.Stdin, os.Stdout, version)

			// Wire commands
			r.Register("quick", func(ctx context.Context, args []string) error {
				return runDeterministic(agent.TaskQuick, runFlags{ctx: ctx})
			})
			// No "yes" here: a dangerous step is asked about, as it is on
			// the command line.
			r.Register("update", func(ctx context.Context, args []string) error {
				return runDeterministic(agent.TaskUpdate, runFlags{ctx: ctx})
			})
			r.Register("clean", func(ctx context.Context, args []string) error {
				return runDeterministic(agent.TaskClean, runFlags{ctx: ctx})
			})
			r.Register("analyze", func(ctx context.Context, args []string) error {
				return runDeterministic(agent.TaskAnalyze, runFlags{ctx: ctx})
			})
			r.Register("health", func(ctx context.Context, args []string) error {
				return runDeterministic(agent.TaskHealth, runFlags{ctx: ctx})
			})
			r.Register("doctor", func(ctx context.Context, args []string) error {
				return runDoctor(os.Stdout)
			})
			r.Register("net", func(ctx context.Context, args []string) error {
				if len(args) == 0 {
					args = []string{"audit"}
				}
				return runSub(ctx, netCmd(), args)
			})
			r.Register("audit", func(ctx context.Context, args []string) error {
				if len(args) == 0 {
					args = []string{"ssh"}
				}
				return runSub(ctx, auditCmd(), args)
			})
			r.Register("privacy", func(ctx context.Context, args []string) error {
				return runSub(ctx, privacyCmd(), args)
			})
			r.Register("dev", func(ctx context.Context, args []string) error {
				if len(args) == 0 {
					args = []string{"status"}
				}
				return runSub(ctx, devCmd(), args)
			})
			r.Register("steps", func(ctx context.Context, args []string) error {
				return runSub(ctx, stepsCmd(), args)
			})
			r.Register("status", func(ctx context.Context, args []string) error {
				return runDoctor(os.Stdout)
			})
			r.Register("full", func(ctx context.Context, args []string) error {
				return runSub(ctx, fullCmd(), args)
			})
			r.Register("ultra", func(ctx context.Context, args []string) error {
				return runSub(ctx, ultraCmd(), args)
			})
			r.Register("magic", func(ctx context.Context, args []string) error {
				return runSub(ctx, magicCmd(), args)
			})
			r.Register("custom", func(ctx context.Context, args []string) error {
				return runSub(ctx, customCmd(), args)
			})
			r.Register("mac", func(ctx context.Context, args []string) error {
				return runSub(ctx, macCmd(), args)
			})
			r.Register("git", func(ctx context.Context, args []string) error {
				return runSub(ctx, gitCmd(), args)
			})
			r.Register("disk", func(ctx context.Context, args []string) error {
				return runSub(ctx, diskCmd(), args)
			})
			r.Register("docker", func(ctx context.Context, args []string) error {
				return runSub(ctx, dockerCmd(), args)
			})
			r.Register("agents", func(ctx context.Context, args []string) error {
				return runSub(ctx, agentsCmd(), args)
			})
			r.Register("assist", func(ctx context.Context, args []string) error {
				return runSub(ctx, assistCmd(), args)
			})
			r.Register("skills", func(ctx context.Context, args []string) error {
				return runSub(ctx, skillsCmd(), args)
			})
			r.Register("logs", func(ctx context.Context, args []string) error {
				return runSub(ctx, logsCmd(), args)
			})
			r.Register("notes", func(ctx context.Context, args []string) error {
				return runSub(ctx, notesCmd(), args)
			})
			r.Register("pending", func(ctx context.Context, args []string) error {
				return runSub(ctx, pendingCmd(), args)
			})
			r.Register("history", func(ctx context.Context, args []string) error {
				return runSub(ctx, historyCmd(), args)
			})
			r.Register("schedule", func(ctx context.Context, args []string) error {
				return runSub(ctx, scheduleCmd(), args)
			})

			fmt.Println()
			return r.Run(cmd.Context())
		},
	}
}

// runSub runs a command of omega from inside the shell, the way the command
// line would: cobra finds the subcommand by name, checks the arguments and
// hands the handler a real command to write to.
func runSub(ctx context.Context, c *cobra.Command, args []string) error {
	if args == nil {
		args = []string{}
	}
	c.SetArgs(args)
	c.SetOut(os.Stdout)
	c.SetErr(os.Stderr)
	c.SilenceUsage = true
	c.SilenceErrors = true
	return c.ExecuteContext(ctx)
}

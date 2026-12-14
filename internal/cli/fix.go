package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/secrets"
)

func fixCmd(f *runFlags) *cobra.Command {
	var logFile string
	c := &cobra.Command{
		Use:     "fix [error...]",
		Short:   i18n.T("cmd.fix"),
		Long:    i18n.T("cmd.fix_long"),
		Example: "  omega fix\n  omega fix \"brew upgrade fails with a permission error\"\n  make 2>&1 | omega fix -\n  omega fix --log build.log",
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			run := *f
			prompt, err := fixPrompt(cmd, args, logFile, run.prompt)
			if err != nil {
				return err
			}
			run.prompt = prompt
			return runTask(agent.TaskFix, run)
		},
	}
	c.Flags().StringVar(&logFile, "log", "", i18n.T("flag.fix_log"))
	// Only the agent's flags: fixing is the model's work, and the flags of
	// a run without it (--no-ai, --json, -q, -v, --fail-on-*) would only
	// make the command fail.
	bindAgentFlags(c.Flags(), f)
	return c
}

const maxFixBytes = 256 << 10

func fixPrompt(cmd *cobra.Command, args []string, logFile, prompt string) (string, error) {
	logSet, promptSet := cmd.Flags().Changed("log"), cmd.Flags().Changed("prompt")
	stdin := len(args) == 1 && args[0] == "-"
	if (logSet && promptSet) || ((logSet || promptSet) && len(args) > 0) || (!stdin && slices.Contains(args, "-")) {
		return "", usageErr(cmd, i18n.T("err.sources", "--log, --prompt, -, [error...]"))
	}
	var input io.Reader
	switch {
	case logSet:
		if strings.TrimSpace(logFile) == "" {
			return "", usageErr(cmd, i18n.T("err.fix_empty"))
		}
		file, err := os.Open(logFile)
		if err != nil {
			return "", fmt.Errorf("--log: %w", err)
		}
		defer file.Close()
		input = file
	case stdin:
		input = cmd.InOrStdin()
	case promptSet:
		input = strings.NewReader(prompt)
	case len(args) > 0:
		size := len(args) - 1
		for _, a := range args {
			size += len(a)
			if size > maxFixBytes {
				return "", usageErr(cmd, i18n.T("err.fix_size", maxFixBytes))
			}
		}
		input = strings.NewReader(strings.Join(args, " "))
	default:
		return "", nil
	}
	b, err := io.ReadAll(io.LimitReader(input, maxFixBytes+1))
	if err != nil {
		return "", err
	}
	if len(b) > maxFixBytes {
		return "", usageErr(cmd, i18n.T("err.fix_size", maxFixBytes))
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return "", usageErr(cmd, i18n.T("err.fix_empty"))
	}
	clean := runner.Scrub(secrets.Scrub(string(b)))
	if promptSet {
		return clean, nil
	}
	return "Diagnose and fix this error:\n\n```\n" + clean + "\n```", nil
}

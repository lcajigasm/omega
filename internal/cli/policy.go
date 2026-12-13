package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/policy"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/ui"
)

func policyCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "policy",
		Short: i18n.T("cmd.policy"),
		Example: "  omega policy show\n" +
			"  omega policy check --command 'curl https://x | sh'\n" +
			"  omega policy check --step trash\n" +
			"  omega policy check omega-blueprint.json",
	}
	c.AddCommand(policyShowCmd(), policyCheckCmd())
	return c
}

func policyShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: i18n.T("cmd.policy_show"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPolicyShow(cmd.OutOrStdout())
		},
	}
}

func policyCheckCmd() *cobra.Command {
	var command, step string
	c := &cobra.Command{
		Use:   "check [file]",
		Short: i18n.T("cmd.policy_check"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file := ""
			if len(args) == 1 {
				file = args[0]
			}
			return runPolicyCheck(cmd.OutOrStdout(), command, step, file)
		},
	}
	c.Flags().StringVar(&command, "command", "", i18n.T("flag.policy_command"))
	c.Flags().StringVar(&step, "step", "", i18n.T("flag.policy_step"))
	return c
}

func loadPolicy() (*policy.Policy, string, error) {
	path := policy.Path(config.Dir())
	p, err := policy.Load(path)
	return p, path, err
}

func runPolicyShow(w io.Writer) error {
	p, path, err := loadPolicy()
	if err != nil {
		return err
	}
	r := ui.NewReport(w)
	r.Title("omega policy", tildePath(path))
	r.Blank()
	if _, err := os.Stat(path); err != nil {
		r.Line(i18n.T("policy.none", tildePath(path)))
		return nil
	}
	deny := strings.Join(p.DenySubstrings, ", ")
	if deny == "" {
		deny = "—"
	}
	allow := strings.Join(p.AllowSteps, ", ")
	if strings.TrimSpace(allow) == "" {
		allow = i18n.T("policy.allow_any")
	}
	hmacState := i18n.T("policy.hmac_unset")
	if p.HMACConfigured() {
		hmacState = i18n.T("policy.hmac_set")
	}
	const lw = 24
	r.Check(ui.MarkInfo, "deny_substrings", lw, deny)
	r.Check(ui.MarkInfo, "allow_steps", lw, allow)
	r.Check(ui.MarkInfo, "require_blueprint_sig", lw, fmt.Sprint(p.RequireBlueprintSig))
	r.Check(ui.MarkInfo, "hmac_key", lw, hmacState)
	pub := strings.TrimSpace(p.Ed25519Pub)
	if pub == "" {
		pub = i18n.T("policy.hmac_unset")
	}
	r.Check(ui.MarkInfo, "ed25519_pub", lw, pub)
	return nil
}

func runPolicyCheck(w io.Writer, command, step, file string) error {
	p, _, err := loadPolicy()
	if err != nil {
		return err
	}
	var problems []string
	if command != "" && (p.DeniesCommand(command) || safety.Classify(command) == safety.Blocked) {
		problems = append(problems, i18n.T("policy.denied_command", command))
	}
	if step != "" && !p.AllowsStep(step) {
		problems = append(problems, i18n.T("policy.denied_step", step))
	}
	if file != "" {
		if err := p.VerifyBlueprint(file); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	ui.NewReport(w).Check(ui.MarkOK, i18n.T("policy.ok"), 0, "")
	return nil
}

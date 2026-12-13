package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/customsteps"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/stepsign"
)

func stepsVerifyCmd() *cobra.Command {
	var keyPath string
	c := &cobra.Command{
		Use:   "verify <file>",
		Short: i18n.T("cmd.steps_verify"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, err := stepKey(keyPath)
			if err != nil {
				return err
			}
			var file customsteps.CustomStepsFile
			if _, err := toml.DecodeFile(args[0], &file); err != nil {
				return err
			}
			if len(file.Steps) == 0 {
				return fmt.Errorf("%s", i18n.T("steps.unsigned", args[0]))
			}
			w := cmd.OutOrStdout()
			for _, s := range file.Steps {
				if strings.TrimSpace(s.Signature) == "" {
					return fmt.Errorf("%s", i18n.T("steps.unsigned", s.ID))
				}
				if !stepsign.Verify(key, s.ID, s.Command, s.Signature) {
					return fmt.Errorf("%s", i18n.T("steps.verify_bad", s.ID))
				}
				fmt.Fprintln(w, i18n.T("steps.verify_ok", s.ID))
			}
			noteFeature("cli.steps_verify")
			return nil
		},
	}
	c.Flags().StringVar(&keyPath, "key", "", i18n.T("flag.steps_key"))
	return c
}

func stepsSignCmd() *cobra.Command {
	var keyPath, id, command string
	c := &cobra.Command{
		Use:   "sign",
		Short: i18n.T("cmd.steps_sign"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if id == "" || command == "" {
				return usageErr(cmd, i18n.T("steps.sign_need"))
			}
			key, err := stepKey(keyPath)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), stepsign.Sign(key, id, command))
			return nil
		},
	}
	c.Flags().StringVar(&keyPath, "key", "", i18n.T("flag.steps_key"))
	c.Flags().StringVar(&id, "id", "", i18n.T("flag.steps_sign_id"))
	c.Flags().StringVar(&command, "command", "", i18n.T("flag.steps_sign_command"))
	return c
}

func stepKey(path string) ([]byte, error) {
	if path == "" {
		path = config.Dir() + "/steps.key"
	}
	key, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s", i18n.T("steps.need_key"))
	}
	key = []byte(strings.TrimSpace(string(key)))
	if len(key) == 0 {
		return nil, fmt.Errorf("%s", i18n.T("steps.need_key"))
	}
	return key, nil
}

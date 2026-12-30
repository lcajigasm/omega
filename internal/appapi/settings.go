// Package appapi holds APIs shared by the CLI and the desktop app without
// pulling in Cobra or the full cli god-package.
package appapi

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
)

var configEfforts = []string{"low", "medium", "high", "xhigh", "max"}

// Settings are the values of the settings screen.
type Settings struct {
	Language       string  `json:"language"` // "auto" or a language code
	Approval       string  `json:"approval"`
	Effort         string  `json:"effort"` // "" leaves it to the provider
	Timeout        string  `json:"timeout"`
	SmartCostRatio float64 `json:"smartCostRatio"`
	Catalog        bool    `json:"catalog"` // the public model catalogue may be downloaded
	Model          string  `json:"model"`   // "auto" or a fixed model
	Path           string  `json:"path"`    // where the configuration file is
}

// GetSettings reads the settings.
func GetSettings() (Settings, error) {
	cfg, err := config.Load()
	if err != nil {
		return Settings{}, err
	}
	model := cfg.ModelFor(cfg.Provider)
	if model == "" {
		model = "auto"
	}
	return Settings{Language: cfg.Language, Approval: cfg.Approval, Effort: strings.ToLower(cfg.Effort), Timeout: cfg.Timeout,
		SmartCostRatio: cfg.SmartCostRatio, Catalog: cfg.Catalog != config.CatalogOff, Model: model, Path: config.Path()}, nil
}

// SetConfig changes one setting, as `omega config set` does. A new language
// takes effect at once.
func SetConfig(k, v string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	switch k {
	case "provider":
		if err := validProvider(v); err != nil {
			return err
		}
		cfg.Provider = v
		cfg.Model = cfg.Providers[v].Model
	case "model":
		if strings.EqualFold(strings.TrimSpace(v), "auto") {
			v = ""
		}
		cfg.Model = v
		pc := cfg.Providers[cfg.Provider]
		pc.Model = v
		cfg.Providers[cfg.Provider] = pc
	case "effort":
		v = strings.ToLower(strings.TrimSpace(v))
		if v != "" && !slices.Contains(configEfforts, v) {
			return fmt.Errorf("%s", i18n.T("err.bad_effort", v, strings.Join(configEfforts, ", ")))
		}
		cfg.Effort = v
	case "approval":
		if v != config.ApproveDangerous && v != config.ApproveAll && v != config.ApproveNever {
			return fmt.Errorf("%s", i18n.T("config.bad_approval"))
		}
		cfg.Approval = v
	case "language":
		if v != "auto" && i18n.Normalize(v) == "" {
			return fmt.Errorf("%s", i18n.T("config.bad_language", v))
		}
		cfg.Language = v
	case "command_timeout":
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			if err == nil {
				err = fmt.Errorf("must be greater than zero")
			}
			return fmt.Errorf("%s", i18n.T("config.bad_duration", err))
		}
		cfg.Timeout = v
	case "max_turns":
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return fmt.Errorf("%s", i18n.T("config.bad_max_turns", -1))
		}
		if n < 0 {
			return fmt.Errorf("%s", i18n.T("config.bad_max_turns", n))
		}
		cfg.MaxTurns = &n
	case "smart_cost_ratio":
		ratio, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return fmt.Errorf("%s", i18n.T("config.bad_smart_cost_ratio"))
		}
		cfg.SmartCostRatio = ratio
	case "model_catalog":
		v = strings.ToLower(strings.TrimSpace(v))
		if v != "" && v != config.CatalogLive && v != config.CatalogOff {
			return fmt.Errorf("%s", i18n.T("config.bad_catalog", v))
		}
		cfg.Catalog = v
	case "telemetry":
		v = strings.ToLower(strings.TrimSpace(v))
		if v != "on" && v != "off" {
			return fmt.Errorf("%s", i18n.T("config.bad_telemetry", v))
		}
		cfg.Telemetry = v
	case "feedback":
		v = strings.ToLower(strings.TrimSpace(v))
		if v != "ask" && v != "off" {
			return fmt.Errorf("%s", i18n.T("config.bad_feedback", v))
		}
		cfg.Feedback = v
	case "skip_steps":
		cfg.SkipSteps = nil
		for _, s := range strings.Split(v, ",") {
			if s = strings.TrimSpace(s); s != "" {
				cfg.SkipSteps = append(cfg.SkipSteps, s)
			}
		}
	case "profile":
		v = strings.ToLower(strings.TrimSpace(v))
		if v != "" && !config.ValidProfile(v) {
			return fmt.Errorf("%s", i18n.T("config.bad_profile", v))
		}
		cfg.Profile = v
		config.ApplyProfile(cfg)
	default:
		return fmt.Errorf("%s", i18n.T("config.unknown_key", k))
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := cfg.Save(); err != nil {
		return err
	}
	if k == "language" {
		i18n.Init(cfg.Language)
	}
	return nil
}

func validProvider(name string) error {
	if _, ok := llm.Lookup(name); !ok {
		names := make([]string, 0, len(llm.Providers))
		for _, p := range llm.Providers {
			names = append(names, p.Name)
		}
		return fmt.Errorf("%s", i18n.T("err.unknown_provider", name, strings.Join(names, ", ")))
	}
	return nil
}

package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/BurntSushi/toml"
)

// DisplayCopy removes endpoints, which can contain credentials in any URL component.
func (c Config) DisplayCopy() *Config {
	providers := make(map[string]ProviderConfig, len(c.Providers))
	for name, p := range c.Providers {
		if p.BaseURL != "" {
			p.BaseURL = "[redacted]"
		}
		providers[name] = p
	}
	c.Providers = providers
	return &c
}

type Setting struct {
	Value  any    `json:"value"`
	Source string `json:"source"`
}

// Explain accounts for explicit values even when equal to the default.
func Explain() (map[string]Setting, error) {
	c, err := Load()
	if err != nil {
		return nil, err
	}
	if err = c.Validate(); err != nil {
		return nil, err
	}
	raw := Default()
	md, err := toml.DecodeFile(Path(), raw)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	result := map[string]Setting{}
	var visit func(reflect.Value, []string)
	visit = func(v reflect.Value, path []string) {
		for i := 0; i < v.NumField(); i++ {
			name := strings.Split(v.Type().Field(i).Tag.Get("toml"), ",")[0]
			if name == "" {
				continue
			}
			field := v.Field(i)
			key := append(path, name)
			if field.Kind() == reflect.Map && field.Len() > 0 {
				for _, k := range field.MapKeys() {
					val := field.MapIndex(k)
					sub := append(key, k.String())
					if val.Kind() == reflect.Struct {
						visit(val, sub)
					} else {
						result[strings.Join(sub, ".")] = Setting{val.Interface(), "config.toml"}
					}
				}
				continue
			}
			source := "default"
			if md.IsDefined(key...) {
				source = "config.toml"
			}
			if c.Profile != "" && ((name == "command_timeout" && raw.Timeout != c.Timeout && c.Timeout == laptopTimeout) || (name == "skip_steps" && !reflect.DeepEqual(raw.SkipSteps, c.SkipSteps))) {
				source = "profile:" + c.Profile
			}
			result[strings.Join(key, ".")] = Setting{field.Interface(), source}
		}
	}
	visit(reflect.ValueOf(*c.DisplayCopy()), nil)
	return result, nil
}

// Migrate canonicalizes the original settings without persisting profile overrides.
func Migrate() (string, error) {
	path := savePath()
	original, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	raw := Default()
	md, err := toml.Decode(string(original), raw)
	if err != nil || len(md.Undecoded()) > 0 {
		return "", errors.New("invalid or unknown configuration fields")
	}
	if err = raw.Validate(); err != nil {
		return "", err
	}
	// TOML omitempty drops explicitly empty collections.
	if len(raw.SkipSteps) == 0 {
		raw.SkipSteps = nil
	}
	if len(raw.DiskBudgets) == 0 {
		raw.DiskBudgets = nil
	}
	var buf bytes.Buffer
	if err = toml.NewEncoder(&buf).Encode(raw); err != nil {
		return "", err
	}
	check := Default()
	if _, err = toml.Decode(buf.String(), check); err != nil || !raw.SameSettings(check) {
		return "", errors.New("configuration round trip failed")
	}
	f, err := os.CreateTemp(filepath.Dir(path), "config.toml.backup-*")
	if err != nil {
		return "", err
	}
	_, err = f.Write(original)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		os.Remove(f.Name())
		return "", errors.Join(err, closeErr)
	}
	current, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(original, current) {
		return f.Name(), errors.New("configuration changed during migration")
	}
	return f.Name(), writeAtomic(path, buf.Bytes())
}

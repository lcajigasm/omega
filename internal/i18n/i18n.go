// Package i18n translates omega's user-facing text. Supported languages are
// English, Spanish, French, German and Portuguese; English is the fallback.
package i18n

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

// OS is the operating system the wording is chosen for. A key may have a
// second entry, "<key>@other", used everywhere but on macOS: the few texts
// that name the Mac have one. Tests replace it.
var OS = runtime.GOOS

// Supported lists the language codes omega ships translations for, in the
// column order used by the messages table.
var Supported = []string{"en", "es", "fr", "de", "pt"}

// Names maps each supported code to the language's English name, which is
// what the agent is told to reply in.
var Names = map[string]string{
	"en": "English",
	"es": "Spanish",
	"fr": "French",
	"de": "German",
	"pt": "Portuguese",
}

// Native maps each supported code to the language's own name, which is what
// a language picker shows.
var Native = map[string]string{
	"en": "English",
	"es": "Español",
	"fr": "Français",
	"de": "Deutsch",
	"pt": "Português",
}

var current = "en"

// Init selects the language: OMEGA_LANG, then the configured language, then
// the system locale (LC_ALL, LC_MESSAGES, LANG), then English.
func Init(configured string) {
	for _, cand := range []string{os.Getenv("OMEGA_LANG"), configured, os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG")} {
		if code := Normalize(cand); code != "" {
			current = code
			return
		}
	}
	current = "en"
}

// Normalize turns values such as "es_ES.UTF-8" or "pt-BR" into a supported
// code, or "" when the language is not supported.
func Normalize(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if len(v) < 2 || v == "c" || v == "posix" {
		return ""
	}
	code := v[:2]
	if _, ok := Names[code]; ok {
		return code
	}
	return ""
}

// Use makes code the active language until the returned function puts the
// previous one back, whatever OMEGA_LANG says: the man page is written in
// English in every locale.
func Use(code string) (restore func()) {
	prev := current
	if _, ok := Names[code]; ok {
		current = code
	}
	return func() { current = prev }
}

// Lang returns the active language code.
func Lang() string { return current }

// T returns the translation of key in the active language, formatted with args.
func T(key string, args ...any) string {
	row, ok := messages[key]
	if !ok {
		return key
	}
	if OS != "darwin" {
		if other, ok := messages[key+"@other"]; ok {
			row = other
		}
	}
	s := ""
	for i, code := range Supported {
		if code == current && i < len(row) {
			s = row[i]
		}
	}
	if s == "" {
		s = row[0]
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// N translates a text that counts something, in the form the number asks
// for: key+".one" for one (in French also for zero), key for any other
// number. key itself holds the plural, so a caller that uses T still gets a
// grammatical sentence for every number but one. Without args, n is the only
// argument.
func N(key string, n int, args ...any) string {
	if len(args) == 0 {
		args = []any{n}
	}
	if singular(n) {
		if _, ok := messages[key+".one"]; ok {
			return T(key+".one", args...)
		}
	}
	return T(key, args...)
}

// singular reports whether n takes the singular in the active language.
func singular(n int) bool {
	if current == "fr" {
		return n == 0 || n == 1
	}
	return n == 1
}

// In returns the translation of key in a given language, whatever the active
// one is, or fallback when the key or that language's text is missing. The
// website uses it to name the steps on each of its pages.
func In(lang, key, fallback string) string {
	row, ok := messages[key]
	if !ok {
		return fallback
	}
	for i, code := range Supported {
		if code == lang && i < len(row) && row[i] != "" {
			return row[i]
		}
	}
	return fallback
}

// TOr translates key, or returns fallback when no translation exists.
func TOr(key, fallback string) string {
	if _, ok := messages[key]; ok {
		return T(key)
	}
	return fallback
}

// IsYes reports whether an answer means "yes" in any supported language.
func IsYes(answer string) bool {
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes", "s", "si", "sí", "sim", "o", "oui", "j", "ja":
		return true
	}
	return false
}

// IsNo reports whether an answer means "no" in any supported language.
func IsNo(answer string) bool {
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "n", "no", "non", "nein", "não", "nao":
		return true
	}
	return false
}

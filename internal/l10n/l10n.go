// Package l10n owns DevTote's user-facing copy and language catalogs.
package l10n

import (
	"embed"
	"encoding/json"
	"io/fs"
	"strings"
	"sync"

	"github.com/egoist/mygo/i18n"
	// MyGo's controls and native dialogs keep their own strings. The
	// Chinese catalog is registered so switching to 简体中文 translates
	// the framework too, not only DevTote's catalog.
	_ "github.com/egoist/mygo/locales/zh-Hans"
)

//go:embed locales/*.json
var files embed.FS

// Catalog is DevTote's registered application catalog. The framework resolves
// its locale and also applies catalog overrides to native controls.
var Catalog = mustCatalog()

func mustCatalog() *i18n.Catalog {
	sub, err := fs.Sub(files, "locales")
	if err != nil {
		panic(err)
	}
	catalog, err := i18n.NewCatalog(sub, "en")
	if err != nil {
		panic(err)
	}
	i18n.Register(catalog)
	return catalog
}

// Languages returns the languages DevTote ships, source language first.
func Languages() []string { return Catalog.Languages() }

// T returns the message for key in the application's current language.
func T(key string) string { return Catalog.Format(i18n.Locale(), key, nil) }

// Tf returns a message formatted with named ICU MessageFormat arguments.
func Tf(key string, args map[string]any) string {
	return Catalog.Format(i18n.Locale(), key, args)
}

// Raw returns a literal message without ICU interpolation. It is intended
// for source samples whose braces and quotes are content, not placeholders.
func Raw(key string) string { return RawIn(i18n.Locale(), key) }

// RawIn returns key's literal message in locale, falling back to English,
// and key itself when neither has it.
func RawIn(locale, key string) string {
	raw.once.Do(raw.load)
	for _, lang := range []string{languageOf(locale), "en"} {
		if text, ok := raw.messages[lang][key]; ok {
			return text
		}
	}
	return key
}

// rawCatalog reads the embedded catalogs as JSON, without ICU parsing.
type rawCatalog struct {
	once     sync.Once
	messages map[string]map[string]string
}

var raw rawCatalog

func (r *rawCatalog) load() {
	r.messages = make(map[string]map[string]string, 2)
	for _, name := range []string{"en", "zh-Hans"} {
		data, err := files.ReadFile("locales/" + name + ".json")
		if err != nil {
			continue
		}
		var messages map[string]string
		if err := json.Unmarshal(data, &messages); err != nil {
			continue
		}
		r.messages[name] = messages
	}
}

// languageOf names the catalog a locale resolves to.
func languageOf(locale string) string {
	if strings.HasPrefix(strings.ToLower(locale), "zh") {
		return "zh-Hans"
	}
	return "en"
}

// Search returns both languages' search aliases. Command IDs stay stable,
// and a person can find the same command before or after a language switch.
func Search(key string) string {
	return Catalog.Format("en", key, nil) + " " + Catalog.Format("zh-Hans", key, nil)
}

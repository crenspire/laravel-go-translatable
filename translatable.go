// Package translatable stores Laravel Go model attributes in several
// languages, in the spirit of spatie/laravel-translatable.
//
// A translatable attribute is a JSON column holding one string per locale,
// such as {"en": "Hello", "hi": "नमस्ते"}, and a translatable.Text field on
// the model:
//
//	type Post struct {
//		ID    int64             `json:"id"`
//		Title translatable.Text `json:"title"`
//	}
//
//	post := models.Post{Title: translatable.Of("en", "Hello", "hi", "नमस्ते")}
//	title := post.Title.Get(r) // in the request's locale, or the fallback
//
// Install it by listing it in laravel.Options.Packages:
//
//	Packages: []laravel.Package{translatable.New()},
package translatable

import (
	"context"
	"fmt"
	"slices"

	laravel "go.laravel.com"
)

// How [Localize] and [JSON] render a Text in a response.
const (
	// RenderLocale renders a Text as its string in the current locale, with
	// the fallback applied, as "title": "Hello".
	RenderLocale = "locale"
	// RenderMap renders a Text as every translation, as
	// "title": {"en": "Hello", "hi": "नमस्ते"}.
	RenderMap = "map"
)

// Config is the package's settings.
type Config struct {
	// Locale is the locale used when the context carries none.
	// TRANSLATABLE_LOCALE sets it, then APP_LOCALE, and it is en unless set.
	Locale string
	// FallbackLocale is read when a translation is missing in the current
	// locale. TRANSLATABLE_FALLBACK_LOCALE sets it, then APP_FALLBACK_LOCALE,
	// and it is Locale unless set.
	FallbackLocale string
	// FallbackAny reads any translation there is when both the locale and the
	// fallback are missing, rather than "". TRANSLATABLE_FALLBACK_ANY sets
	// it, and it is off unless set.
	FallbackAny bool
	// Locales lists the locales the application supports, such as en,hi. The
	// SetLocale middleware ignores others, and the AllowedLocales rule rejects
	// them. TRANSLATABLE_LOCALES sets it as a comma-separated list; empty
	// allows any locale.
	Locales []string
	// Render is how Localize and JSON render a Text: RenderLocale or
	// RenderMap. TRANSLATABLE_RENDER sets it, and it is RenderLocale unless
	// set. A Text that isn't localized always encodes as its map.
	Render string
	// Middleware adds the SetLocale middleware to the web and api middleware
	// groups. TRANSLATABLE_MIDDLEWARE sets it, and it is on unless set.
	Middleware bool
	// QueryParameter is the query string parameter that picks the locale,
	// as in ?locale=hi. TRANSLATABLE_QUERY sets it, and it is locale unless
	// set; empty turns it off.
	QueryParameter string
	// SessionKey is the session key that remembers the locale picked with
	// QueryParameter. TRANSLATABLE_SESSION_KEY sets it, and it is locale
	// unless set; empty turns it off.
	SessionKey string
	// AcceptLanguage picks the locale from the Accept-Language header when
	// the query string and session don't. It needs Locales to match against.
	// TRANSLATABLE_ACCEPT_LANGUAGE sets it, and it is on unless set.
	AcceptLanguage bool
}

// Translatable is the package. Install it with laravel.Options.Packages.
type Translatable struct {
	configure []func(cfg *Config)
	cfg       Config
}

// New returns the package. Each configure function changes the settings that
// the package read from the environment:
//
//	translatable.New(func(cfg *translatable.Config) {
//		cfg.Locales = []string{"en", "hi"}
//	})
func New(configure ...func(cfg *Config)) *Translatable {
	return &Translatable{configure: configure}
}

// Register installs the package in an application.
func (t *Translatable) Register(app *laravel.Registrar) error {
	env := app.Env()
	locale := env.String("TRANSLATABLE_LOCALE", env.String("APP_LOCALE", "en"))
	cfg := Config{
		Locale:         locale,
		FallbackLocale: env.String("TRANSLATABLE_FALLBACK_LOCALE", env.String("APP_FALLBACK_LOCALE", locale)),
		FallbackAny:    env.Bool("TRANSLATABLE_FALLBACK_ANY", false),
		Locales:        env.List("TRANSLATABLE_LOCALES"),
		Render:         env.String("TRANSLATABLE_RENDER", RenderLocale),
		Middleware:     env.Bool("TRANSLATABLE_MIDDLEWARE", true),
		QueryParameter: env.String("TRANSLATABLE_QUERY", "locale"),
		SessionKey:     env.String("TRANSLATABLE_SESSION_KEY", "locale"),
		AcceptLanguage: env.Bool("TRANSLATABLE_ACCEPT_LANGUAGE", true),
	}
	for _, change := range t.configure {
		change(&cfg)
	}

	if err := cfg.check(); err != nil {
		return err
	}
	t.cfg = cfg

	app.Services(t)
	if cfg.Middleware {
		app.Middleware(func(m *laravel.Middleware) {
			m.Web.Append(SetLocale{})
			m.API.Append(SetLocale{})
		})
	}

	return nil
}

func (cfg Config) check() error {
	for _, locale := range append([]string{cfg.Locale, cfg.FallbackLocale}, cfg.Locales...) {
		if !validLocale(locale) {
			return fmt.Errorf("translatable: the locale %q may hold only letters, digits, _, and -, since it is a key in JSON paths: check TRANSLATABLE_LOCALE, TRANSLATABLE_FALLBACK_LOCALE, and TRANSLATABLE_LOCALES", locale)
		}
	}
	if len(cfg.Locales) > 0 && !slices.Contains(cfg.Locales, cfg.FallbackLocale) {
		return fmt.Errorf("translatable: the fallback locale %q isn't one of TRANSLATABLE_LOCALES %v: add it to the list", cfg.FallbackLocale, cfg.Locales)
	}
	if cfg.Render != RenderLocale && cfg.Render != RenderMap {
		return fmt.Errorf("translatable: TRANSLATABLE_RENDER is %q, but it may be locale or map", cfg.Render)
	}

	return nil
}

// Config returns the settings the package registered with.
func (t *Translatable) Config() Config {
	return t.cfg
}

// From returns the Translatable that ctx's application installed. It panics
// if the application didn't list the package in laravel.Options.Packages.
func From(ctx context.Context) *Translatable {
	return laravel.ServicesOf[*Translatable](ctx)
}

// validLocale reports whether locale is a key that every dialect's JSON
// path accepts without escaping, as go.laravel.com/db requires.
func validLocale(locale string) bool {
	if locale == "" {
		return false
	}
	for _, r := range locale {
		if !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}

	return true
}

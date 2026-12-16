package translatable

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/web"
)

type localeKey struct{}

// WithLocale returns a copy of ctx whose current locale is locale. Use it
// for work outside a request, such as a queued job that renders an email in
// the recipient's language:
//
//	ctx = translatable.WithLocale(ctx, user.Locale)
func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}

// Locale returns ctx's current locale: the one WithLocale or the SetLocale
// middleware set, or Config.Locale.
func Locale(ctx context.Context) string {
	if locale, ok := ctx.Value(localeKey{}).(string); ok && locale != "" {
		return locale
	}

	return From(ctx).cfg.Locale
}

// FallbackLocale returns the locale read when a translation is missing:
// Config.FallbackLocale.
func FallbackLocale(ctx context.Context) string {
	return From(ctx).cfg.FallbackLocale
}

// SetLocale is a middleware that picks each request's locale, from the
// first of these that names one:
//
//  1. the query string parameter Config.QueryParameter, as in ?locale=hi,
//     which it also remembers in the session under Config.SessionKey;
//  2. the session's Config.SessionKey;
//  3. the Accept-Language header, matched against Config.Locales.
//
// A locale outside Config.Locales, when it is set, is ignored. The package
// adds SetLocale to the web and api groups unless Config.Middleware is off.
type SetLocale struct{}

// Handle sets the request's locale and passes it on.
func (SetLocale) Handle(r *web.Request, next web.Next) *web.Response {
	cfg := From(r).cfg

	locale := ""
	if cfg.QueryParameter != "" {
		if picked := r.URL.Query().Get(cfg.QueryParameter); cfg.supports(picked) {
			locale = picked
			if cfg.SessionKey != "" && r.HasSession() {
				r.Session().Put(cfg.SessionKey, locale)
			}
		}
	}
	if locale == "" && cfg.SessionKey != "" && r.HasSession() {
		if remembered, ok := r.Session().Value[string](cfg.SessionKey); ok && cfg.supports(remembered) {
			locale = remembered
		}
	}
	if locale == "" && cfg.AcceptLanguage && len(cfg.Locales) > 0 {
		locale = negotiate(r.Header.Get("Accept-Language"), cfg.Locales)
	}
	if locale == "" {
		return next(r)
	}

	return next(r.WithContext(WithLocale(r, locale)))
}

// supports reports whether locale may be the current locale.
func (cfg Config) supports(locale string) bool {
	return validLocale(locale) && (len(cfg.Locales) == 0 || slices.Contains(cfg.Locales, locale))
}

// negotiate returns the supported locale the Accept-Language header prefers
// most, matching hi-IN to hi when only hi is supported, or "".
func negotiate(header string, supported []string) string {
	best, bestQuality := "", 0.0
	for part := range strings.SplitSeq(header, ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		quality := 1.0
		if q, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			if parsed, err := strconv.ParseFloat(q, 64); err == nil {
				quality = parsed
			}
		}
		if quality <= bestQuality {
			continue
		}
		if match := matchLocale(tag, supported); match != "" {
			best, bestQuality = match, quality
		}
	}

	return best
}

// matchLocale returns the supported locale that tag names, comparing
// without case and accepting a tag's language alone (hi for hi-IN).
func matchLocale(tag string, supported []string) string {
	tag = strings.ReplaceAll(tag, "_", "-")
	language, _, _ := strings.Cut(tag, "-")
	for _, candidate := range []string{tag, language} {
		for _, locale := range supported {
			if strings.EqualFold(strings.ReplaceAll(locale, "_", "-"), candidate) {
				return locale
			}
		}
	}

	return ""
}

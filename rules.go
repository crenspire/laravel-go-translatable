package translatable

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.laravel.com/validation"
)

// RequireFallback is a validation rule that requires a translation in the
// fallback locale, so every model can always be shown in some language:
//
//	type PostForm struct {
//		Title translatable.Text `json:"title"`
//	}
//
//	func (f *PostForm) Rules() validation.Rules {
//		return validation.For(f,
//			rule.Field(&f.Title, translatable.RequireFallback{}, translatable.AllowedLocales{}),
//		)
//	}
//
// The field may be a translatable.Text or a map of locales to strings. It
// fails a missing field too.
type RequireFallback struct{}

// Validate checks that the field has a translation in the fallback locale.
func (RequireFallback) Validate(ctx context.Context, field validation.Field) error {
	return RequireLocales{FallbackLocale(ctx)}.Validate(ctx, field)
}

// Implicit makes the rule check missing and empty fields.
func (RequireFallback) Implicit() bool { return true }

// RequireLocales is a validation rule that requires a translation in each
// of its locales:
//
//	rule.Field(&f.Title, translatable.RequireLocales{"en", "hi"})
type RequireLocales []string

// Validate checks that the field has a translation in every locale.
func (r RequireLocales) Validate(ctx context.Context, field validation.Field) error {
	translations, err := translationsOf(field.Value)
	if err != nil {
		return field.Fail("The :attribute field must be an object of translations, such as {\"en\": \"...\"}.")
	}
	var missing []string
	for _, locale := range r {
		if strings.TrimSpace(translations[locale]) == "" {
			missing = append(missing, locale)
		}
	}
	if len(missing) == 0 {
		return nil
	}

	return &validation.Failure{
		Rule:    "translatable_required",
		Message: "The :attribute field needs a translation in :locales.",
		Replace: map[string]string{"locales": strings.Join(missing, ", ")},
	}
}

// Implicit makes the rule check missing and empty fields.
func (RequireLocales) Implicit() bool { return true }

// AllowedLocales is a validation rule that rejects translations in locales
// outside its list, or, when the list is empty, outside Config.Locales. With
// neither, it allows any locale that a JSON path may hold.
type AllowedLocales []string

// Validate checks the field's locales.
func (a AllowedLocales) Validate(ctx context.Context, field validation.Field) error {
	translations, err := translationsOf(field.Value)
	if err != nil {
		return field.Fail("The :attribute field must be an object of translations, such as {\"en\": \"...\"}.")
	}
	allowed := []string(a)
	if len(allowed) == 0 {
		allowed = From(ctx).cfg.Locales
	}
	for _, locale := range slices.Sorted(maps.Keys(translations)) {
		if !validLocale(locale) || len(allowed) > 0 && !slices.Contains(allowed, locale) {
			return &validation.Failure{
				Rule:    "translatable_locale",
				Message: "The :attribute field has a translation in :locale, which isn't a supported language.",
				Replace: map[string]string{"locale": locale},
			}
		}
	}

	return nil
}

// translationsOf reads a field's value as translations: a Text, a pointer to
// one, or a map of locales to strings. nil reads as none.
func translationsOf(value any) (map[string]string, error) {
	switch value := value.(type) {
	case nil:
		return map[string]string{}, nil
	case Text:
		return value.All(), nil
	case *Text:
		if value == nil {
			return map[string]string{}, nil
		}
		return value.All(), nil
	case map[string]string:
		return value, nil
	case map[string]any:
		translations := make(map[string]string, len(value))
		for locale, text := range value {
			switch text := text.(type) {
			case string:
				translations[locale] = text
			case nil:
			default:
				return nil, fmt.Errorf("translatable: the %s translation is a %T", locale, text)
			}
		}
		return translations, nil
	}

	return nil, fmt.Errorf("translatable: a %T isn't translations", value)
}

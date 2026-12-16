package translatable

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Text is a translatable attribute: one string per locale, stored in a JSON
// column as {"en": "Hello", "hi": "नमस्ते"}. Back it with table.JSON (or
// table.JSONB) in the migration:
//
//	table.JSON("title")
//
// The zero Text holds no translations. Its methods that change it copy the
// translations first, so two copies of a Text never change each other, and
// model.Update sees the change.
type Text struct {
	values map[string]string
	// render, when Localize set it, makes the Text encode as one string.
	render *rendering
}

// rendering is the locale a localized Text encodes in.
type rendering struct {
	locale, fallback string
	any              bool
}

// Of returns a Text from locale and value pairs:
//
//	title := translatable.Of("en", "Hello", "hi", "नमस्ते")
//
// It panics when it is given an odd number of strings.
func Of(pairs ...string) Text {
	if len(pairs)%2 != 0 {
		panic("translatable.Of needs locale and value pairs, such as Of(\"en\", \"Hello\")")
	}
	values := make(map[string]string, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		values[pairs[i]] = pairs[i+1]
	}

	return Text{values: values}
}

// FromMap returns a Text holding a copy of translations.
func FromMap(translations map[string]string) Text {
	return Text{values: maps.Clone(translations)}
}

// Get returns the translation in ctx's current locale, or in the fallback
// locale when that one is missing:
//
//	title := post.Title.Get(r)
func (t Text) Get(ctx context.Context) string {
	return t.In(ctx, Locale(ctx))
}

// In returns the translation in locale. When it is missing, In tries the
// locale's language alone (hi for hi-IN), then the fallback locale, then,
// with Config.FallbackAny, any translation.
func (t Text) In(ctx context.Context, locale string) string {
	cfg := From(ctx).cfg

	return t.lookup(locale, cfg.FallbackLocale, cfg.FallbackAny)
}

// Exactly returns the translation in locale without any fallback, and
// whether there is one.
func (t Text) Exactly(locale string) (string, bool) {
	value, ok := t.values[locale]

	return value, ok && value != ""
}

// Has reports whether t holds a non-empty translation in locale.
func (t Text) Has(locale string) bool {
	_, ok := t.Exactly(locale)

	return ok
}

// Set sets the translation in locale. An empty value forgets it.
func (t *Text) Set(locale, value string) {
	values := maps.Clone(t.values)
	if values == nil {
		values = map[string]string{}
	}
	if value == "" {
		delete(values, locale)
	} else {
		values[locale] = value
	}
	t.values = values
}

// Forget removes the translations in locales.
func (t *Text) Forget(locales ...string) {
	values := maps.Clone(t.values)
	for _, locale := range locales {
		delete(values, locale)
	}
	t.values = values
}

// All returns a copy of every translation, keyed by locale.
func (t Text) All() map[string]string {
	all := make(map[string]string, len(t.values))
	for locale, value := range t.values {
		if value != "" {
			all[locale] = value
		}
	}

	return all
}

// Locales returns the locales t holds a translation in, sorted.
func (t Text) Locales() []string {
	return slices.Sorted(maps.Keys(t.All()))
}

// IsZero reports whether t holds no translation, so json's omitzero omits
// it.
func (t Text) IsZero() bool {
	return len(t.All()) == 0
}

func (t Text) lookup(locale, fallback string, anyLocale bool) string {
	if value, ok := t.Exactly(locale); ok {
		return value
	}
	if language, _, found := strings.Cut(strings.ReplaceAll(locale, "_", "-"), "-"); found {
		if value, ok := t.Exactly(language); ok {
			return value
		}
	}
	if value, ok := t.Exactly(fallback); ok {
		return value
	}
	if locales := t.Locales(); anyLocale && len(locales) > 0 {
		return t.values[locales[0]]
	}

	return ""
}

// Value encodes t as a JSON object for the database.
func (t Text) Value() (driver.Value, error) {
	data, err := json.Marshal(t.All())
	if err != nil {
		return nil, err
	}

	return string(data), nil
}

// Scan decodes a JSON object from the database. NULL scans as a Text with
// no translations, and a value that isn't a string, such as a number, is
// kept as its JSON text.
func (t *Text) Scan(src any) error {
	var data []byte
	switch src := src.(type) {
	case nil:
		*t = Text{}
		return nil
	case string:
		data = []byte(src)
	case []byte:
		data = src
	default:
		return fmt.Errorf("translatable: a translatable column holds JSON text, but this one holds a %T", src)
	}

	return t.decode(data)
}

// MarshalJSON encodes t as its translations, or, once Localize has
// localized it with RenderLocale, as its string in the current locale.
func (t Text) MarshalJSON() ([]byte, error) {
	if t.render != nil {
		return json.Marshal(t.lookup(t.render.locale, t.render.fallback, t.render.any))
	}

	return json.Marshal(t.All())
}

// UnmarshalJSON decodes a JSON object of translations, such as a form's
// {"en": "Hello", "hi": "नमस्ते"}. null decodes as no translations.
func (t *Text) UnmarshalJSON(data []byte) error {
	return t.decode(data)
}

func (t *Text) decode(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("translatable: a translatable value is a JSON object of locales, such as {\"en\": \"Hello\"}: %w", err)
	}
	values := make(map[string]string, len(raw))
	for locale, message := range raw {
		var value string
		if err := json.Unmarshal(message, &value); err != nil {
			if string(message) == "null" {
				continue
			}
			value = string(message)
		}
		values[locale] = value
	}
	*t = Text{values: values}

	return nil
}

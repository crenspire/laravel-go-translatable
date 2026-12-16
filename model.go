package translatable

import (
	"context"
	"fmt"
	"reflect"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// SetTranslation writes one translation of m's column in place, without
// rewriting the others, and reloads the column on m:
//
//	err := translatable.SetTranslation(r, &post, "title", "hi", "नमस्ते")
//
// It runs model.Update with the JSON path column->locale, so the model's
// Updating hook and Updated event run as for any update.
func SetTranslation[M any](ctx context.Context, m *M, column, locale, value string) error {
	if !validLocale(locale) {
		return fmt.Errorf("translatable: the locale %q may hold only letters, digits, _, and -", locale)
	}

	return model.Update(ctx, m, db.Values{column + "->" + locale: value})
}

// ForgetTranslation removes the translations in locales from m's column and
// saves the column.
func ForgetTranslation[M any](ctx context.Context, m *M, column string, locales ...string) error {
	text, err := textOf(m, column)
	if err != nil {
		return err
	}
	text.Forget(locales...)

	return model.Update(ctx, m, db.Values{column: text})
}

// Translations returns every translation of m's column, keyed by locale.
func Translations[M any](m *M, column string) (map[string]string, error) {
	text, err := textOf(m, column)
	if err != nil {
		return nil, err
	}

	return text.All(), nil
}

// textOf returns a copy of the Text that holds m's column.
func textOf[M any](m *M, column string) (Text, error) {
	v := reflect.ValueOf(m).Elem()
	for _, f := range db.Fields(v.Type()) {
		if f.Column != column {
			continue
		}
		value, err := v.FieldByIndexErr(f.Index)
		if err != nil {
			return Text{}, err
		}
		switch text := value.Interface().(type) {
		case Text:
			return text, nil
		case *Text:
			if text == nil {
				return Text{}, nil
			}
			return *text, nil
		}

		return Text{}, fmt.Errorf("translatable: %s's %s column is a %s, but a translatable column is a translatable.Text", v.Type().Name(), column, value.Type())
	}

	return Text{}, fmt.Errorf("translatable: %s has no %s column", v.Type().Name(), column)
}

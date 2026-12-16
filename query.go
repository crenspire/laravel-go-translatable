package translatable

import (
	"go.laravel.com/model"
)

// The query scopes read a JSON key of the column with the framework's
// column->key path, which each database dialect compiles to its own JSON
// function (->> on PostgreSQL, json_extract on SQLite and MySQL).

// WhereTranslation is a query scope that keeps the models whose column has
// value in locale:
//
//	posts, err := model.Query[models.Post]().
//		Scope(translatable.WhereTranslation[models.Post]("slug", translatable.Locale(r), slug)).
//		Get(r)
func WhereTranslation[M any](column, locale, value string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		return q.WhereEq(path(column, locale), value)
	}
}

// WhereTranslationIn is a query scope that keeps the models whose column
// has value in any of locales.
func WhereTranslationIn[M any](column string, locales []string, value string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		if len(locales) == 0 {
			return q.WhereRaw("0 = 1")
		}

		return q.WhereGroup(func(q *model.Builder[M]) *model.Builder[M] {
			for _, locale := range locales {
				q = q.OrWhereEq(path(column, locale), value)
			}

			return q
		})
	}
}

// WhereTranslationContains is a query scope that keeps the models whose
// column in locale contains text, ignoring case, for search boxes.
func WhereTranslationContains[M any](column, locale, text string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		return q.WhereLike(path(column, locale), "%"+text+"%", false)
	}
}

// WhereHasTranslation is a query scope that keeps the models whose column
// has a translation in locale.
func WhereHasTranslation[M any](column, locale string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		return q.WhereJSONContainsKey(path(column, locale))
	}
}

// WhereMissingTranslation is a query scope that keeps the models whose
// column has no translation in locale, to find work for translators.
func WhereMissingTranslation[M any](column, locale string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		return q.WhereJSONDoesntContainKey(path(column, locale))
	}
}

// OrderByTranslation is a query scope that sorts models by their column in
// locale.
func OrderByTranslation[M any](column, locale string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		return q.OrderBy(path(column, locale))
	}
}

// path returns the JSON path of column's translation in locale. A locale
// the framework can't put in a path fails the query with an error naming
// it.
func path(column, locale string) string {
	return column + "->" + locale
}

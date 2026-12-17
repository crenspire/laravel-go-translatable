# Translatable

<!-- crenspire:header -->
[![Go Reference](https://pkg.go.dev/badge/github.com/crenspire/laravel-go-translatable.svg)](https://pkg.go.dev/github.com/crenspire/laravel-go-translatable) ![Laravel Go 0.4](https://img.shields.io/badge/Laravel%20Go-0.4-ff2d20) ![Go 1.27+](https://img.shields.io/badge/go-1.27%2B-00add8) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Also available for Laravel Rust: [crenspire/laravel-rust-translatable](https://github.com/crenspire/laravel-rust-translatable).

<!-- crenspire:docs -->
**Documentation:** [crenspire.github.io/laravel-go-translatable](https://crenspire.github.io/laravel-go-translatable/)

Translatable model attributes for [Laravel Go](https://laravel.com/go), in the spirit of `spatie/laravel-translatable`.

> [!NOTE]
> Laravel Go is in beta (0.x). This package targets `go.laravel.com` v0.4 and may need changes when the framework releases breaking changes.

- [Installation](#installation)
- [Configuration](#configuration)
- [Translatable attributes](#translatable-attributes)
- [The current locale](#the-current-locale)
- [Writing translations](#writing-translations)
- [Querying](#querying)
- [JSON responses](#json-responses)
- [Validation](#validation)
- [Testing](#testing)
- [Roadmap](#roadmap)

## Installation

```shell
go get github.com/crenspire/laravel-go-translatable
```

List the package in `bootstrap/app.go`:

```go
Packages: []laravel.Package{translatable.New()},
```

The package has no tables. Each translatable attribute is a JSON column of your own model.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `TRANSLATABLE_LOCALE` | `APP_LOCALE`, then `en` | Locale when a request or context names none. |
| `TRANSLATABLE_FALLBACK_LOCALE` | `APP_FALLBACK_LOCALE`, then the locale | Read when a translation is missing. |
| `TRANSLATABLE_FALLBACK_ANY` | `false` | When both are missing, read any translation rather than `""`. |
| `TRANSLATABLE_LOCALES` | any | Supported locales, comma-separated (`en,hi`). Must include the fallback. |
| `TRANSLATABLE_RENDER` | `locale` | How `translatable.JSON` renders a `Text`: `locale` (one string) or `map` (every translation). |
| `TRANSLATABLE_MIDDLEWARE` | `true` | Add `SetLocale` to the `web` and `api` groups. |
| `TRANSLATABLE_QUERY` | `locale` | Query parameter that picks the locale (`?locale=hi`); empty turns it off. |
| `TRANSLATABLE_SESSION_KEY` | `locale` | Session key remembering the picked locale; empty turns it off. |
| `TRANSLATABLE_ACCEPT_LANGUAGE` | `true` | Pick the locale from `Accept-Language` (needs `TRANSLATABLE_LOCALES`). |

Locales are JSON keys, so they may hold only letters, digits, `_`, and `-`. `Register` rejects others at startup.

## Translatable attributes

Declare the column with `table.JSON` (or `table.JSONB`) and the field as a `translatable.Text`:

```go
// migration
table.JSON("title")

// models/post.go
type Post struct {
	model.Model

	ID    int64             `json:"id"`
	Title translatable.Text `json:"title"`
}
```

The column stores `{"en": "Hello", "hi": "नमस्ते"}`:

```go
post := models.Post{Title: translatable.Of("en", "Hello", "hi", "नमस्ते")}
err := model.Create(r, &post)

post.Title.Get(r)              // in the request's locale, else the fallback
post.Title.In(r, "hi")         // in hi, else hi's language, else the fallback
post.Title.Exactly("fr")       // "", false: no fallback
post.Title.Has("hi")           // true
post.Title.All()               // map[en:Hello hi:नमस्ते]
post.Title.Locales()           // [en hi]
```

`In("hi-IN")` reads `hi` when there's no `hi-IN` translation. A `NULL` column reads as a `Text` with no translations.

## The current locale

The `SetLocale` middleware sets each request's locale from `?locale=`, then the session, then `Accept-Language`, ignoring locales outside `TRANSLATABLE_LOCALES`. Read it with `translatable.Locale(r)`.

Outside a request, such as in a queued job, the context carries no locale, so set one yourself:

```go
ctx = translatable.WithLocale(ctx, user.Locale)
```

## Writing translations

`Set` and `Forget` change the field; save it with `model.Update`. Both copy the translations first, so the update sees the change:

```go
title := post.Title
title.Set("fr", "Bonjour")
err := model.Update(r, &post, db.Values{"title": title})
```

To write one translation in place, without rewriting the others (using the framework's `column->key` updates):

```go
err := translatable.SetTranslation(r, &post, "title", "hi", "नमस्ते")
err = translatable.ForgetTranslation(r, &post, "title", "fr")
all, err := translatable.Translations(&post, "title")
```

## Querying

The scopes read JSON keys with the framework's `column->key` paths, which each database compiles to its own JSON functions:

```go
q := model.Query[models.Post]()

q.Scope(translatable.WhereTranslation[models.Post]("slug", translatable.Locale(r), slug))
q.Scope(translatable.WhereTranslationIn[models.Post]("title", []string{"en", "hi"}, "Hello"))
q.Scope(translatable.WhereTranslationContains[models.Post]("title", "en", search))
q.Scope(translatable.WhereHasTranslation[models.Post]("title", "hi"))
q.Scope(translatable.WhereMissingTranslation[models.Post]("title", "hi"))
q.Scope(translatable.OrderByTranslation[models.Post]("title", "en"))
```

## JSON responses

`web.JSON(post)` renders a `Text` as every translation. To render each `Text` as one string in the request's locale, as `TRANSLATABLE_RENDER=locale` says, use `translatable.JSON`, or `translatable.Localize` for Inertia props:

```go
return translatable.JSON(r, posts)    // "title": "नमस्ते" for ?locale=hi

return inertia.Render("Posts/Show", inertia.Props{"post": translatable.Localize(r, post)})

// One endpoint that differs, such as an admin form:
return web.JSON(translatable.LocalizeAs(r, post, translatable.RenderMap))
```

`Localize` returns a copy and leaves your models as they are. It reaches `Text` values in exported fields, pointers, slices, maps, and interfaces.

## Validation

Accept a `translatable.Text` (or a `map[string]string`) in a form and check it with the package's rules:

```go
type PostForm struct {
	Title translatable.Text `json:"title"`
}

func (f *PostForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, translatable.RequireFallback{}, translatable.AllowedLocales{}),
	)
}
```

- `RequireFallback{}` requires a translation in the fallback locale.
- `RequireLocales{"en", "hi"}` requires each listed locale.
- `AllowedLocales{}` rejects locales outside `TRANSLATABLE_LOCALES` (or outside its own list).

## Testing

```shell
go test ./...
```

The tests use an in-memory SQLite database, so they need no services.

## Roadmap

- Translatable slugs together with `crenspire/sluggable`
- Storing the locale in queued jobs automatically
- A per-user locale resolver hook for `SetLocale`

## More packages

This package is one of crenspire's community packages for Laravel Go. See them all at [github.com/crenspire](https://github.com/crenspire).

## License

MIT

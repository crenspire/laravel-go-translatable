package translatable_test

import (
	"context"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"github.com/crenspire/laravel-go-translatable"
)

// Post is a test model with a translatable title.
type Post struct {
	ID        int64             `json:"id"`
	Title     translatable.Text `json:"title"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.JSON("title")
		table.Timestamps()
	})
}

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"DATABASE_URL":                 "sqlite::memory:",
			"TRANSLATABLE_LOCALE":          "en",
			"TRANSLATABLE_FALLBACK_LOCALE": "en",
			"TRANSLATABLE_LOCALES":         "en,hi,fr",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{translatable.New()},
		Migrations: []db.Migration{
			{Name: "0001_01_01_000000_create_posts_table", Run: createPostsTable},
		},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/posts/{post}", func(r *web.Request) *web.Response {
					post, err := model.FromRoute[Post](r, "post")
					if err != nil {
						return web.Fail(err)
					}

					return translatable.JSON(r, post)
				})
				route.Get("/posts/{post}/raw", func(r *web.Request) *web.Response {
					post, err := model.FromRoute[Post](r, "post")
					if err != nil {
						return web.Fail(err)
					}

					return web.JSON(post)
				})
			},
		},
	}, with...)
}

func createPost(t testing.TB, ctx context.Context, title translatable.Text) Post {
	t.Helper()

	post := Post{Title: title}
	if err := model.Create(ctx, &post); err != nil {
		t.Fatal(err)
	}

	return post
}

func must(t testing.TB, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func equal[T comparable](t testing.TB, got, want T) {
	t.Helper()

	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

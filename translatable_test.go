package translatable_test

import (
	"strconv"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/crenspire/laravel-go-translatable"
)

func TestTextReadsTheCurrentLocaleWithFallback(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	title := translatable.Of("en", "Hello", "hi", "नमस्ते")

	equal(t, title.Get(ctx), "Hello")
	equal(t, title.Get(translatable.WithLocale(ctx, "hi")), "नमस्ते")
	equal(t, title.Get(translatable.WithLocale(ctx, "hi-IN")), "नमस्ते")
	equal(t, title.Get(translatable.WithLocale(ctx, "fr")), "Hello")
	_, ok := title.Exactly("fr")
	equal(t, ok, false)

	title.Set("fr", "Bonjour")
	equal(t, title.In(ctx, "fr"), "Bonjour")
	title.Forget("fr", "hi")
	equal(t, strings.Join(title.Locales(), ","), "en")
}

func TestTextsRoundTripThroughTheDatabase(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	post := createPost(t, ctx, translatable.Of("en", "Hello"))

	must(t, translatable.SetTranslation(ctx, &post, "title", "hi", "नमस्ते"))
	equal(t, post.Title.In(ctx, "hi"), "नमस्ते")

	fresh, err := model.Find[Post](ctx, post.ID)
	must(t, err)
	all := fresh.Title.All()
	equal(t, all["en"], "Hello")
	equal(t, all["hi"], "नमस्ते")

	must(t, translatable.ForgetTranslation(ctx, &fresh, "title", "hi"))
	translations, err := translatable.Translations(&fresh, "title")
	must(t, err)
	equal(t, len(translations), 1)
}

func TestQueryScopes(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	hello := createPost(t, ctx, translatable.Of("en", "Hello", "hi", "नमस्ते"))
	bye := createPost(t, ctx, translatable.Of("en", "Goodbye"))

	found, err := model.Query[Post]().Scope(translatable.WhereTranslation[Post]("title", "hi", "नमस्ते")).Get(ctx)
	must(t, err)
	equal(t, len(found), 1)
	equal(t, found[0].ID, hello.ID)

	found, err = model.Query[Post]().
		Scope(translatable.WhereTranslationIn[Post]("title", []string{"hi", "en"}, "Goodbye")).
		Get(ctx)
	must(t, err)
	equal(t, len(found), 1)
	equal(t, found[0].ID, bye.ID)

	found, err = model.Query[Post]().Scope(translatable.WhereMissingTranslation[Post]("title", "hi")).Get(ctx)
	must(t, err)
	equal(t, len(found), 1)
	equal(t, found[0].ID, bye.ID)

	found, err = model.Query[Post]().Scope(translatable.WhereTranslationContains[Post]("title", "en", "GOOD")).Get(ctx)
	must(t, err)
	equal(t, len(found), 1)

	found, err = model.Query[Post]().Scope(translatable.OrderByTranslation[Post]("title", "en")).Get(ctx)
	must(t, err)
	equal(t, found[0].ID, bye.ID)
}

func TestJSONRendersTheRequestsLocale(t *testing.T) {
	client := newApp(t)
	post := createPost(t, client.Context(), translatable.Of("en", "Hello", "hi", "नमस्ते"))
	path := "/api/posts/" + strconv.FormatInt(post.ID, 10)

	client.GetJSON(path).AssertOK().AssertJSONPath("title", "Hello")
	client.GetJSON(path+"?locale=hi").AssertOK().AssertJSONPath("title", "नमस्ते")
	client.GetJSON(path+"?locale=de").AssertJSONPath("title", "Hello")
	client.GetJSON(path+"/raw").AssertJSONPath("title", map[string]string{"en": "Hello", "hi": "नमस्ते"})
	client.WithHeader("Accept-Language", "hi-IN,hi;q=0.9,en;q=0.5").GetJSON(path).AssertJSONPath("title", "नमस्ते")
}

func TestTheMapRendering(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	post := createPost(t, ctx, translatable.Of("en", "Hello"))

	localized := translatable.LocalizeAs(ctx, []Post{post}, translatable.RenderMap).([]Post)
	data, err := localized[0].Title.MarshalJSON()
	must(t, err)
	equal(t, string(data), `{"en":"Hello"}`)

	localized = translatable.Localize(ctx, []Post{post}).([]Post)
	data, err = localized[0].Title.MarshalJSON()
	must(t, err)
	equal(t, string(data), `"Hello"`)

	// The original isn't changed.
	data, err = post.Title.MarshalJSON()
	must(t, err)
	equal(t, string(data), `{"en":"Hello"}`)
}

type postForm struct {
	Title translatable.Text `json:"title"`
}

func TestValidationRules(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()

	validate := func(form postForm) validation.Errors {
		t.Helper()
		errs, err := validation.Validate(ctx, &form,
			rule.Field(&form.Title, translatable.RequireFallback{}, translatable.AllowedLocales{}),
		)
		must(t, err)

		return errs
	}

	equal(t, len(validate(postForm{Title: translatable.Of("en", "Hello", "hi", "नमस्ते")})), 0)
	equal(t, len(validate(postForm{Title: translatable.Of("hi", "नमस्ते")}).Messages("title")), 1)
	equal(t, len(validate(postForm{}).Messages("title")), 1)
	equal(t, len(validate(postForm{Title: translatable.Of("en", "Hello", "de", "Hallo")}).Messages("title")), 1)
}

func TestRegisterChecksTheLocales(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{translatable.New(func(cfg *translatable.Config) {
			cfg.Locales = []string{"hi"}
			cfg.FallbackLocale = "en"
		})},
	})
	if err == nil || !strings.Contains(err.Error(), "TRANSLATABLE_LOCALES") {
		t.Fatalf("got %v, want an error about TRANSLATABLE_LOCALES", err)
	}
}

package translatable

import (
	"context"
	"reflect"
	"sync"

	"go.laravel.com/web"
)

// JSON returns a JSON response of value with every Text in it localized as
// Config.Render says, so with RenderLocale a post's title encodes as
// "Hello" in an English request and "नमस्ते" in a Hindi one:
//
//	return translatable.JSON(r, posts)
func JSON(ctx context.Context, value any) *web.Response {
	return web.JSON(Localize(ctx, value))
}

// Localize returns a copy of value, which may be a model, a pointer, a
// slice, a map, or a struct of them, with every Text in it rendered as
// Config.Render says. Pass the result to web.JSON or as Inertia props:
//
//	return inertia.Render("Posts/Show", inertia.Props{"post": translatable.Localize(r, post)})
//
// value itself isn't changed. A Text that Localize didn't reach, such as
// one in an unexported field, encodes as its map.
func Localize(ctx context.Context, value any) any {
	return LocalizeAs(ctx, value, From(ctx).cfg.Render)
}

// LocalizeAs is Localize with render, RenderLocale or RenderMap, in place
// of Config.Render, for an endpoint that differs from the rest, such as an
// admin form that edits every translation.
func LocalizeAs(ctx context.Context, value any, render string) any {
	if render != RenderLocale || value == nil {
		return value
	}
	cfg := From(ctx).cfg
	r := &rendering{locale: Locale(ctx), fallback: cfg.FallbackLocale, any: cfg.FallbackAny}

	return localized(reflect.ValueOf(value), r, 0).Interface()
}

var textType = reflect.TypeFor[Text]()

// localized returns a copy of v whose Texts render with r. Values of types
// that can't hold a Text are returned as they are.
func localized(v reflect.Value, r *rendering, depth int) reflect.Value {
	if depth > 64 || !holdsText(v.Type()) {
		return v
	}
	if v.Type() == textType {
		text := v.Interface().(Text)
		text.render = r

		return reflect.ValueOf(text)
	}

	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		copied := reflect.New(v.Type().Elem())
		copied.Elem().Set(localized(v.Elem(), r, depth+1))

		return copied
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		copied := reflect.New(v.Type()).Elem()
		copied.Set(localized(v.Elem(), r, depth+1))

		return copied
	case reflect.Struct:
		copied := reflect.New(v.Type()).Elem()
		copied.Set(v)
		for i := range v.NumField() {
			if f := copied.Field(i); f.CanSet() {
				f.Set(localized(v.Field(i), r, depth+1))
			}
		}

		return copied
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		copied := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			copied.Index(i).Set(localized(v.Index(i), r, depth+1))
		}

		return copied
	case reflect.Array:
		copied := reflect.New(v.Type()).Elem()
		for i := range v.Len() {
			copied.Index(i).Set(localized(v.Index(i), r, depth+1))
		}

		return copied
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		copied := reflect.MakeMapWithSize(v.Type(), v.Len())
		for key, value := range v.Seq2() {
			copied.SetMapIndex(key, localized(value, r, depth+1))
		}

		return copied
	}

	return v
}

// texts caches holdsText by type.
var texts sync.Map

// holdsText reports whether a value of type t may hold a Text, directly or
// in an exported field, element, or interface.
func holdsText(t reflect.Type) bool {
	if cached, ok := texts.Load(t); ok {
		return cached.(bool)
	}
	holds := typeHoldsText(t, map[reflect.Type]bool{})
	texts.Store(t, holds)

	return holds
}

// typeHoldsText is holdsText without the cache. A type met again while
// its own answer is being worked out, as in a tree of models, adds nothing
// new, so it counts as holding none there.
func typeHoldsText(t reflect.Type, visiting map[reflect.Type]bool) bool {
	if t == textType {
		return true
	}
	if visiting[t] {
		return false
	}
	visiting[t] = true

	switch t.Kind() {
	case reflect.Interface:
		return true
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
		return typeHoldsText(t.Elem(), visiting)
	case reflect.Struct:
		for i := range t.NumField() {
			if f := t.Field(i); f.IsExported() && typeHoldsText(f.Type, visiting) {
				return true
			}
		}
	}

	return false
}

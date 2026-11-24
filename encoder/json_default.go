package encoder

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/schema"
)

func JsonDefault[T any](options ...schema.Traverser) *Binder[T] {

	return function.ReturnOrPanic(
		NewBinder[T](
			component.Body,
			map[string]string{"body": "json"},
			encoder.NewJsonSonicDefault[any](),
			append(options,
				binder.OptionTagKey([]string{"json", "body"}),
			)...,
		),
	)
}

package encoder

import (
	"github.com/aeralia/function/function"
	"github.com/aeralia/http_binder/binder/option"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/encoder"
)

func JsonDefault[T any]() *Binder[T] {

	return function.OrPanic(NewBinder[T](
		component.Body,
		map[string]string{"body": "json"},
		encoder.NewJsonSonicDefault[any](),
		option.TagKey([]string{"json", "body"}),
	))
}

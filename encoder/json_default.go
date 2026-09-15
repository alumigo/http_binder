package encoder

import (
	"github.com/alumigo/function/function"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/sonic/encoder"
)

func JsonDefault[T any]() *Binder[T] {

	return function.OrPanic(NewBinder[T](
		component.Body,
		map[string]string{"body": "json"},
		encoder.NewJsonSonicDefault[any](),
		binder.OptTagKey([]string{"json", "body"}),
	))
}

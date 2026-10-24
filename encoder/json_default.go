package encoder

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/sonic/encoder"
)

func JsonDefault[T any]() *Binder[T] {

	return function.ReturnOrPanic(NewBinder[T](
		component.Body,
		map[string]string{"body": "json"},
		encoder.NewJsonSonicDefault[any](),
		binder.OptionTagKey([]string{"json", "body"}),
	))
}

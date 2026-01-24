package embedded

import (
	"reflect"

	"github.com/aeralia/http_binder/bind2/bind2"
)

func AddressableResolver(
	bind bind2.Bind,
	resolver func(any) ([]Addressable, bool),
) (_ reflect.Value, _ []Addressable, _ bool) {

	value := bind.New()
	if !value.IsValid() {
		return
	}

	result, ok := resolver(value.Interface())
	if ok {
		return value.Elem(), result, ok
	}

	if value.IsNil() {
		return
	}

	result, ok = resolver(value.Elem())
	if !ok {
		return
	}

	return value, result, ok
}

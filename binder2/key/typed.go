package key

import "github.com/aeralia/http_binder/binder2/parameter"

type Typed struct {
	types parameter.Parameter
	key   Key
}

func NewTyped(Types parameter.Parameter, key Key) *Typed {
	return &Typed{
		types: Types,
		key:   key,
	}
}

package key

import "github.com/aeralia/http_binder/parameter"

type Parameter struct {
	parameter parameter.Parameter
	Key
}

func NewParameter(Types parameter.Parameter, keys ...any) *Parameter {
	return &Parameter{
		parameter: Types,
		Key:       New(keys...),
	}
}

func (this *Parameter) ForParameter(Type parameter.Parameter) bool {

	return this.parameter == Type
}

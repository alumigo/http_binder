package key

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
)

type Std struct {
	keys []any
}

func New(keys ...any) *Std {
	return &Std{
		keys,
	}
}

func (this *Std) ForParameter(Type parameter.Parameter) bool {

	return true
}

func (this *Std) Keys() []any {

	return this.keys
}

func (this *Std) WrapError(err error) error {

	return errors.NewWithKeySkipEmpty(this.keys, err)
}

func (this *Std) Get(con container.Getter) (container.Getter, bool, error) {

	return container.GetPath(con, this.keys)

}

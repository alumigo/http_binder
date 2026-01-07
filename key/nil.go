package key

import (
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
)

var Nil = &NilImpl{}

type NilImpl struct {
}

func NewNil() *NilImpl {

	return Nil
}

func (this *NilImpl) ForParameter(parameter.Parameter) bool {

	return false
}

func (this *NilImpl) WrapError(err error) error {

	return err
}

func (this *NilImpl) Keys() []any {

	return nil
}

func (this *NilImpl) Get(container.Getter) (container.Getter, bool, error) {

	return nil, false, nil

}

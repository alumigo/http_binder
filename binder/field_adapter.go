package binder

import (
	"github.com/aeralia/http_binder/binder/field"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
)

type FieldAdapter[Type any] struct {
	field.Field[Type]
	Setter
}

func NewFieldAdapter[Type any](
	field field.Field[Type],
	setter Setter,
) *FieldAdapter[Type] {

	return &FieldAdapter[Type]{
		Setter: setter,
		Field:  field,
	}
}

func (this *FieldAdapter[Struct]) ForParameter(param parameter.Parameter) (Setter, bool) {

	result, ok := this.Setter.ForParameter(param)
	if !ok {
		return nil, false
	}

	self := *this
	self.Setter = result.(Setter)
	return &self, true
}

func (this *FieldAdapter[Struct]) SetT(target *Struct, source container.Getter) (ok bool, err error) {

	return this.Field.Set(target, source, this.Setter)

}

func (this *FieldAdapter[Struct]) SetDefaultT(target *Struct) (bool, error) {

	return this.Field.SetDefault(target, this.Setter)

}
func (this *FieldAdapter[S]) Set(target any, source container.Getter) (ok bool, err error) {

	return SetTyped[S](this, target, source)
}

func (this *FieldAdapter[S]) SetDefault(target any) (bool, error) {

	return SetDefaultTyped[S](this, target)
}

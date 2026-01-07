package binder

import (
	"github.com/aeralia/http_binder/binder/field"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
)

type FieldAdapter[Type any] struct {
	field.Field[Type]
	field.Bindable
}

func NewFieldAdapter[Type any](
	field field.Field[Type],
	setter field.Bindable,
) *FieldAdapter[Type] {

	return &FieldAdapter[Type]{
		Bindable: setter,
		Field:    field,
	}
}

func (this *FieldAdapter[Struct]) ForParameter(param parameter.Parameter) (*FieldAdapter[Struct], bool) {

	result, ok := this.Bindable.ForParameter(param)
	if !ok {
		return nil, false
	}

	self := *this
	self.Bindable = result
	return &self, true
}

func (this *FieldAdapter[Struct]) SetT(target *Struct, source container.Getter) (ok bool, err error) {

	return this.Field.Set(target, source, this.Bindable)

}

func (this *FieldAdapter[Struct]) SetDefaultT(target *Struct) (bool, error) {

	return this.Field.SetDefault(target, this.Bindable)

}

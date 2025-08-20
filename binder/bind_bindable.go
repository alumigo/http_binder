package binder

import (
	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/value/value"
	"github.com/samber/lo"
)

type BindBindable[Field Bindable[Field], Container any] struct {
	Factory    func() Field
	Val        *BindField[Field, Container]
	Properties []Binder[Field]
}

func NewBindBindable[Field Bindable[Field], Container any](
	factory func() Field,
	bind func(*Container, Field),
	options ...Opt,
) *BindBindable[Field, Container] {

	fn := &BindBindable[Field, Container]{
		Val:     NewBindField(bind),
		Factory: factory,
	}

	fn.Properties = factory().Binder()
	fn.SetOption(options...)

	return fn
}

func (this *BindBindable[Field, Container]) AddConvertibles(conversions []conversion.Convertible) {

	this.Val.AddConvertibles(conversions)
	for _, property := range this.Properties {
		property.AddConvertibles(conversions)
	}
}

func (this *BindBindable[Field, Container]) SetOption(options ...Opt) {

	this.Val.SetOption(options...)
}

func (this *BindBindable[Field, Container]) IsReceiving(Type Source) bool {

	return this.Val.IsReceiving(Type) && Binders[Field](this.Properties).IsReceiving(Type)

}

func (this *BindBindable[Field, Container]) ForType(Type Source) (Binder[Container], bool) {

	val, ok := this.Val.ForType(Type)
	if !ok {
		return nil, false
	}

	properties, ok := Binders[Field](this.Properties).ForTypes(Type)
	if len(properties) == 0 {
		return nil, false
	}

	return &BindBindable[Field, Container]{
		Factory:    this.Factory,
		Val:        val.(*BindField[Field, Container]),
		Properties: properties,
	}, true

}

func (this *BindBindable[Field, Container]) Set(cont *Container, v value.KeyValueGetter) (bool, error) {

	field := lo.ToPtr(this.Factory())

	data := this.Val.Get(v)

	if !data.Valid() {
		return false, errors2.NewTypeFromValue(*new(Field), data, nil)
	}

	assertedValue, ok := data.(value.KeyValueGetter)
	if !ok {
		return false, errors2.NewTypeFromValue(*new(Field), data.Get(), nil)
	}

	var err error
	ok, err = Binders[Field](this.Properties).Set(field, assertedValue)
	if !ok || err != nil {
		return ok, err
	}

	this.Val.Fn(cont, *field)

	return ok, err
}

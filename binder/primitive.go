package binder

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/number/number"
	"github.com/aeralia/value/container"
)

type Primitive[Field number.Number | bool | string | rune] struct {
	ComposeConversion[Field]
	ComposeValidator[Field]
	ComposeDefault[Field]
	ComposeKey[Field]
}

func NewPrimitive[Field number.Number | bool | string | rune](
	opts ...Option[Field],
) BinderT[Field] {

	this := &Primitive[Field]{}

	//result := NewWrapBase[Field](this)

	Options[Field](opts).Apply(this)

	return this

}

func (this *Primitive[T]) SetValue(target *T, source container.Getter) (ok bool, err error) {

	var value T
	raw := source.Get()
	value, ok, err = this.Convert(raw)
	if err != nil {
		return ok, err
	}
	if !ok {
		var val T
		return ok, errors.NewTypeFromValue(val, raw, nil)
	}

	err = this.Validate(value)
	if err != nil {
		return false, err
	}

	*target = value
	return true, nil
}

func (this *Primitive[T]) SetT(target *T, source container.Getter) (ok bool, err error) {

	return this.ComposeKey.SetTo(target, source, this.SetValue)
}

func (this *Primitive[T]) ForParameter(param parameter.Parameter) (BinderT[T], bool) {

	key, ok := this.ComposeKey.ForParameter(param)
	if !ok {
		return nil, false
	}

	self := *this
	self.ComposeKey = key
	return &self, true
}

func (this *Primitive[T]) SetDefaultT(target *T) (bool, error) {

	if this.defaults != nil && !this.defaults.IsEmpty() {

		*target = this.defaults.TypedGet()

		return true, nil
	}

	return false, nil
}

func (this *Primitive[T]) Set(target any, source container.Getter) (ok bool, err error) {

	return SetTyped[T](this, target, source)
}

func (this *Primitive[T]) SetDefault(target any) (bool, error) {

	return SetDefaultTyped[T](this, target)
}

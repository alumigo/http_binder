package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
)

type PointerImpl[Field any] struct {
	ComposeConversion[*Field]
	ComposeValidator[*Field]
	ComposeDefault[*Field]
	ComposeKey[*Field]

	binder BinderT[Field]
}

func Pointer[Field any](
	binder BinderT[Field],
	opts ...Option[*Field],
) BinderT[*Field] {

	this := &PointerImpl[Field]{
		binder: binder,
	}

	//result := NewWrapBase[*Field](this)

	Options[*Field](opts).Apply(this)

	return this

}

func (this *PointerImpl[Field]) ModifyConvertibleRecursive(modifier func([]conversion.Conversion) []conversion.Conversion) {

	this.ComposeConversion.ModifyConvertibleRecursive(modifier)
	this.binder.ModifyConvertibleRecursive(modifier)
}

func (this *PointerImpl[T]) extractNonNil(target **T) *T {

	data := *target

	if data == nil {
		return new(T)
	}

	return data
}

func (this *PointerImpl[T]) ForParameter(param parameter.Parameter) (Setter, bool) {

	var key ComposeKey[*T]
	var ok bool

	if len(this.ComposeKey.key) > 0 {

		key, ok = this.ComposeKey.ForParameter(param)
		if !ok {
			return nil, false
		}
	}

	var binder Setter
	binder, ok = this.binder.ForParameter(param)
	if !ok {
		return nil, false
	}

	self := *this
	self.ComposeKey = key
	self.binder = binder.(BinderT[T])
	return &self, true
}

func (this *PointerImpl[T]) SetValue(target **T, source container.Getter) (ok bool, err error) {

	data := this.extractNonNil(target)

	ok, err = this.binder.SetT(data, source)
	if !ok || err != nil {
		return ok, err
	}

	*target = data
	return
}

func (this *PointerImpl[T]) SetT(target **T, source container.Getter) (ok bool, err error) {

	return this.ComposeKey.SetTo(target, source, this.SetValue)
}

func (this *PointerImpl[T]) SetDefaultT(target **T) (bool, error) {

	if this.defaults != nil && !this.defaults.IsEmpty() {

		*target = this.defaults.TypedGet()

		return true, nil
	}

	data := this.extractNonNil(target)

	ok, err := this.binder.SetDefault(data)
	if !ok || err != nil {
		return ok, err
	}

	*target = data

	return false, nil
}

func (this *PointerImpl[T]) Set(target any, source container.Getter) (ok bool, err error) {

	return SetTyped[*T](this, target, source)
}

func (this *PointerImpl[T]) SetDefault(target any) (bool, error) {

	return SetDefaultTyped[*T](this, target)
}

package binder

import (
	"github.com/aeralia/http_binder/option"
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/value/container"
)

type Primitive[Field any] struct {
	value     *Field
	optionFn  func(option.Option[Field])
	processor option.Processor[Field]
}

func NewPrimitive[Field any](
	value *Field,
	option func(option.Option[Field]),
) *Primitive[Field] {
	return &Primitive[Field]{
		value:    value,
		optionFn: option,
	}
}

func (this *Primitive[Field]) Build(src source.Type, optionFn func(option.BaseOption)) (Executor, bool) {

	opt := option.NewBase[Field]()

	if this.optionFn != nil {
		this.optionFn(opt)
		this.optionFn = nil
	}

	if optionFn != nil {
		optionFn(opt)
	}

	var ok bool
	this.processor, ok = opt.ForType(src)
	return this, ok
}

func (this *Primitive[Field]) Get() *Field {

	return this.value
}

func (this *Primitive[T]) Set(c Binder, v container.Getter, suffix []any) (bool, error) {

	binderT, ok := c.(BinderT[T])
	if !ok {
		panic("binder type error")
	}

	cont, ok, err := this.processor.GetValue(v, suffix)
	if !ok || err != nil {
		return ok, err
	}

	var value T
	value, ok, err = this.processor.Convert(cont.Get())
	if !ok || err != nil {
		return ok, err
	}

	err = this.processor.Validate(value)
	if err != nil {
		return false, err
	}

	*binderT.Get() = value
	return false, nil
}

package binder

import (
	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/number/number"
	"github.com/aeralia/value/container"
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
)

//type Opt1 func() source.BinderSource
//type Opt2[Field any] func() (source.BinderSource, conversion.Conversions[Field])
//
//type Opt3[Field any] interface {
//	Opt1 | Opt2[Field]
//}

type Primitive[Field number.Number | bool | string | rune] struct {
	field    *Field
	optionFn func() source.OptionFn
	options  *source.Option[Field]
	//*source.Option[Field]
}

//func NewPrimitiveO[Opt Opt1 | Opt2[Field], Field number.Number | bool | string | rune](
//	bind *Field,
//	option Opt,
//	// source source.BinderSource,
//	// conversions conversion.Conversions[Field],
//	// option optionFn[Field],
//	// source source.BinderSource,
//	// conversions []conversion.Conversion[Field],
//) *Primitive[Field, Opt1] {
//
//	fn := &Primitive[Field, Opt1]{
//		field:    bind,
//		optionFn: option,
//	}
//
//	return fn
//}

func NewPrimitive[Field number.Number | bool | string | rune](
	bind *Field,
	option func() source.OptionFn,
	// source source.BinderSource,
	// conversions conversion.Conversions[Field],
	// option optionFn[Field],
	// source source.BinderSource,
	// conversions []conversion.Conversion[Field],
) *Primitive[Field] {

	fn := &Primitive[Field]{
		field:    bind,
		optionFn: option,
	}

	return fn
}

//func NewPrimitiveConv[Field number.Number | bool | string | rune](
//	bind *Field,
//	option Opt2[Field],
//	// source source.BinderSource,
//	// conversions conversion.Conversions[Field],
//	// option optionFn[Field],
//	// source source.BinderSource,
//	// conversions []conversion.Conversion[Field],
//) *Primitive[Field, Opt2[Field]] {
//
//	fn := &Primitive[Field, Opt2[Field]]{
//		field:    bind,
//		optionFn: option,
//	}
//
//	return fn
//}

//func (this *Primitive[Field]) IsReceiving(Type source.Source) bool {
//
//	return true
//
//}

func (this *Primitive[Field]) Initialize(Type source.Source, convertibles conversion.Convertibles) []Binder {

	var optionFn source.OptionFn

	if this.optionFn != nil {
		optionFn = this.optionFn()
	} else {
		optionFn = &source.OptionNil{}
	}

	options := source.NewOptionReceiver(optionFn)

	types, converts, ok := options.ForType(Type)
	if !ok {
		return nil
	}

	conversions := conversion.Conversions[Field]{}
	conversions = conversions.AppendConvertibles(converts)
	conversions = conversions.AppendConvertibles(convertibles)
	conversions = arrutil.CloneSlice(conversions)

	return lo.Map(types, func(item source.BinderSource, _ int) Binder {

		return &Primitive[Field]{
			field: nil,
			options: &source.Option[Field]{
				Conversions: conversions,
				Source:      item,
			},
		}
	})

	//
	//switch asserted := any(this.optionFn).(type) {
	//case Opt1:
	//	this.Option.Source = asserted()
	//case Opt2[Field]:
	//	this.Option.Source, this.Option.Conversions = asserted()
	//}
	//
	//this.optionFn = nil

}

//func (this *Primitive[Field]) ForType(Type source.Source) ([]Binder, bool) {
//
//	result, ok := this.options.Source.ForType(Type)
//	if !ok {
//		return nil, false
//	}
//
//	return lo.Map(result, func(item *source.Option, index int) Binder {
//
//		return &Primitive[Field]{
//			field:   nil,
//			options: item,
//		}
//
//	}), true
//
//}

func (this *Primitive[Field]) SetTo(dest *Field, v container.KeyValueGetter, suffix ...any) (_ bool, _ error) {

	result, ok, err := this.options.Source.Get(v, suffix...)
	if !ok || err != nil {
		return ok, err
	}

	{
		var val Field

		rawValue := result.Get()

		val, ok = rawValue.(Field)
		if !ok {

			val, ok, err = this.options.Conversions.Convert(rawValue)
			if err != nil {
				return false, err
			}

			if !ok {
				return false, errors2.NewTypeFromValue(*new(Field), rawValue, nil)
			}
		}

		*dest = val
		return true, nil
	}
}

//func (this *Primitive[Field]) SetTo(res *Field, v container.KeyValueGetter, suffix ...any) (_ bool, _ error) {
//
//	result, ok, err := this.Get(v, suffix...)
//	if !ok || err != nil {
//		return ok, err
//	}
//
//	*res = result
//	return true, nil
//}

func (this *Primitive[Field]) SetToBinder(b Binder, v container.KeyValueGetter, suffix ...any) (err error) {

	bind := b.(*Primitive[Field])
	_, err = this.SetTo(bind.field, v, suffix...)
	return err

}

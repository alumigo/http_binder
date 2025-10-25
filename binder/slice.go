package binder

import (
	"github.com/aeralia/conversion/conversion"
	errorss2 "github.com/aeralia/errors/errorss"
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/value/container"
	errors3 "github.com/aeralia/value/errors"
	"github.com/gookit/goutil/arrutil"
)

type Slice[Field any] struct {
	field    *[]Field
	b        BinderGet[Field]
	optionFn func() source.OptionFn
	options  *source.Option[Field]
}

func NewSlice[Field any](
	bind *[]Field,
	value BinderGet[Field],
	option func() source.OptionFn,
) *Slice[Field] {

	//NewPrimitive[Field]()

	fn := &Slice[Field]{
		field:    bind,
		optionFn: option,
		b:        value,
		//Option: source.Option[Field]{
		//	Source:      source,
		//	Conversions: conversions,
		//},
		//optionFn: optionFn[Field]{
		//	optionFn: option,
		//},
	}

	return fn
}

//func (this *Slice[Field]) IsReceiving(Type source.Source) bool {
//
//	return true
//
//}

//func (this *Slice[Field]) Initialize() {
//
//	//this.value.Initialize(cov)
//}

func (this *Slice[Field]) Initialize(Type source.Source, convertibles conversion.Convertibles) (result []Binder) {

	options := source.NewOptionReceiver(this.optionFn())

	sources, converts, ok := options.ForType(Type)
	if !ok {
		return nil
	}

	conversions := conversion.Conversions[Field]{}
	conversions = conversions.AppendConvertibles(converts)
	conversions = conversions.AppendConvertibles(convertibles)
	conversions = arrutil.CloneSlice(conversions)

	for _, src := range sources {

		subBinders := this.b.Initialize(
			src.Source(),
			convertibles,
		)

		for _, subBinder := range subBinders {

			result = append(result, &Slice[Field]{
				field: nil,
				b:     subBinder.(BinderGet[Field]),
				options: &source.Option[Field]{
					Conversions: conversions,
					Source:      src,
				},
			})
		}
	}

	return result

	//return lo.FlatMap(sources, func(item source.BinderSource, _ int) []Binder {
	//
	//	return lo.Map(subBinders, func(item Binder, _ int) Binder {
	//
	//		return &Slice[Field]{
	//			field: nil,
	//			b:     this.b,
	//			options: &source.Option[Field]{
	//				Conversions: conversions,
	//				Source:      item,
	//			},
	//		}
	//	})
	//})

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

//func (this *Slice[Field]) Initialize() {
//
//	this.optionFn = this.optionFactory()
//}

func (this *Slice[Field]) ForType(Type source.Source) (Binder, bool) {

	//result, ok := this.Source.ForType(Type)
	//if !ok {
	return nil, false
	//}

	//return NewSlice[Field](nil, result, this.Conversions, result.(BinderGet[Field])), true
}

func (this *Slice[Field]) SetTo(dest *[]Field, v container.KeyValueGetter, suffix ...any) (_ bool, _ error) {

	currentLength := len(*dest)
	destVal := *dest

	var errs errorss2.Errors
	oks := false

	for i := 0; true; i++ {

		var value Field
		if i < currentLength {
			value = destVal[i]
		}

		ok, err := this.b.SetTo(&value, v, i)
		if err != nil {
			errs = append(errs, errors3.NewInvalidAtKey(i, err))
		}
		if !ok {
			break
		}

		destVal = append(destVal, value)
		oks = true

	}

	if len(errs) > 0 {
		return false, errors3.NewInvalidValue(errs)
	}

	if oks {
		*dest = destVal
	}

	return true, nil

}

func (this *Slice[Field]) SetToBinder(b Binder, v container.KeyValueGetter, suffix ...any) (err error) {

	bind := b.(*Slice[Field])
	_, err = this.SetTo(bind.field, v, suffix...)
	return err

}

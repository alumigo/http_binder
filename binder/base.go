package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
)

type Base[Field any, Container any] struct {
	sources     source.Sources
	conversions conversion.Conversions[Field]
	validators  validator.Validators[Field]
	defaults    *container.StdValue[Field]

	binder BinderOption[Field, Container]
}

func NewBase[T any, B any](
	binder BinderOption[T, B],
	sources []source.Source,
) *Base[T, B] {
	return &Base[T, B]{
		sources:  sources,
		defaults: container.NewValueEmpty[T](),
		binder:   binder,
	}
}

func (b *Base[Field, Container]) AddSource(source ...source.Source) Binder[Container] {
	b.sources = append(b.sources, source...)
	return b.binder
}

func (b *Base[Field, Container]) Validators() validator.Validators[Field] {

	return b.validators
}

func (b *Base[Field, Container]) AddConversion(conversion ...conversion.Conversion[Field]) BinderOption[Field, Container] {
	b.conversions = append(b.conversions, conversion...)
	return b.binder
}

func (b *Base[Field, Container]) AddConvertible(convertible ...conversion.Convertible) Binder[Container] {

	c := conversion.Conversions[Field]{}

	b.AddConversion(c.AddConvertibles(convertible)...)
	return b.binder
}

func (b *Base[Field, Container]) SetDefaults(def Field) BinderOption[Field, Container] {

	_ = b.defaults.TypedSet(def)
	return b.binder
}

func (b *Base[Field, Container]) SetValidators(validators ...validator.Validator[Field]) BinderOption[Field, Container] {

	b.validators = append(b.validators, validators...)
	return b.binder
}

func (this *Base[Field, Container]) GetValue(v container.Getter, suffix ...any) (data container.Getter, ok bool, err error) {

	return this.sources.GetValue(v, suffix...)
}

func (this *Base[Field, Container]) Convert(data any) (result Field, err error) {

	var ok bool
	result, ok = data.(Field)
	if ok {
		return
	}

	if len(this.conversions) != 0 {

		result, ok, err = this.conversions.Convert(data)
		if ok || err != nil {
			return
		}
	}

	//err = errors.New("VALUE TYPE DOES NOT MATCH AAA")
	return
}

func (this *Base[Field, Container]) Validate(value Field) (err error) {

	if len(this.validators) == 0 {
		return
	}

	return this.validators.Validate(value)

}
func (this *Base[Field, Container]) Default() (Field, bool) {

	return this.defaults.TypedGet(), this.defaults.IsSet()

}

func (b *Base[Field, Container]) ForType(src source.Type) *Base[Field, Container] {

	if len(b.sources) == 0 {
		return b
	}

	sources := lo.Filter(b.sources, func(item source.Source, index int) bool {
		return item.Source() == src
	})

	if len(sources) == 0 {
		return nil
	}

	clone := *b
	clone.sources = sources
	clone.conversions = arrutil.CloneSlice(clone.conversions)
	return &clone

}

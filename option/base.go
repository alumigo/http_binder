package option

import (
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Base[T any] struct {
	conversion conversion.Conversions[T]
	source     source.Sources
	validator  validator.Validators[T]
}

func NewBase[T any]() *Base[T] {

	return &Base[T]{}
}

func (this *Base[Type]) Source(convertibles ...source.Source) {

	this.source = slices.Clip(append(this.source, convertibles...))
}

func (this *Base[Type]) Convertibles(convertibles ...conversion.Convertible) {

	this.conversion = slices.Clip(this.conversion.AddConvertibles(convertibles))
}

func (this *Base[Type]) Validators(validator ...validator.Validator[Type]) {

	this.validator = slices.Clip(append(this.validator, validator...))
}

func (this *Base[Type]) Conversion(convertibles ...conversion.Conversion[Type]) {

	this.conversion = slices.Clip(append(this.conversion, convertibles...))
}

func (this *Base[Type]) ForType(T source.Type) (Processor[Type], bool) {

	sources, ok := this.source.ForType(T)
	if !ok {
		self := *this
		self.source = sources
		return &self, true
	}
	return nil, false
}

func (this *Base[Type]) GetValue(v container.Getter, suffix []any) (data container.Getter, ok bool, err error) {

	return this.source.Get(v, suffix)
}

func (this *Base[Type]) Validate(validator Type) error {

	return this.validator.Validate(validator)
}

func (this *Base[Type]) Convert(value any) (result Type, ok bool, err error) {

	return this.conversion.Convert(value)
}

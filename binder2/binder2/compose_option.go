package binder2

import (
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/http_binder/binder2/parameter"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type ComposeOption[Type any] struct {
	conversion conversion.Conversions[Type]
	key        key.Keys
	validator  validator.Validators[Type]
	//children   []Option
	//returns    Return
}

//func (this *ComposeOption[Type]) OptionT(options ...OptT[Type]) {
//
//	OptionApplierT(this, options)
//
//}
//func (this *ComposeOption[Type]) Option(options ...Opt) {
//
//	OptionApplier(this, options)
//
//}

func (this *ComposeOption[Type]) ForParameter(param parameter.Parameter) (*ComposeOption[Type], bool) {

	result, ok := this.key.ForParameter(param)
	if !ok {
		return nil, false
	}

	self := *this
	self.key = result

	return &self, true

	//return lo.Map(result, func(item key.GetKey, index int) *ComposeOption[Type] {
	//
	//	keys, ok := item.(key.Keys)
	//	if ok {
	//		self.key = keys
	//	} else {
	//		self.key = key.Keys{item}
	//	}
	//
	//	return &self
	//
	//}), true
}

func (this *ComposeOption[Type]) GetConvertibles() conversion.Convertibles {

	return this.conversion.Convertible()

}

func (this *ComposeOption[Type]) Convertibles(convertibles []conversion.Convertible) /*Return */ {

	this.conversion = slices.Clip(this.conversion.AddConvertibles(convertibles))

	return
	//return this.returns

}

func (this *ComposeOption[Field]) ConvertiblesRecursive(convertibles []conversion.Convertible) /*Schema[Field]*/ {

	//for _, child := range this.children {
	//	child.AddConvertiblesRecursive(convertibles)
	//}

	this.Convertibles(convertibles)
}

//func (this *ComposeOption[Type]) AddConvertiblesRecursive(convertibles ...conversion.Convertible) /*Return*/ {
//
//	/*return*/
//	this.GetConvertibles(convertibles...)
//}

func (this *ComposeOption[Type]) GetValidators() validator.Validator[Type] {

	return this.validator
}

func (this *ComposeOption[Type]) Validators(validator []validator.Validator[Type]) /*Return*/ {

	this.validator = slices.Clip(append(this.validator, validator...))
	//return this.returns

}

func (this *ComposeOption[Type]) GetConversion() conversion.Conversions[Type] {

	return this.conversion
}

func (this *ComposeOption[Type]) Conversion(convertibles []conversion.Conversion[Type]) /*Return*/ {

	this.conversion = slices.Clip(append(this.conversion, convertibles...))
	//return this.returns

}

func (this *ComposeOption[Type]) Key(keys []key.Key) /*Return*/ {

	this.key = slices.Clip(append(this.key, keys...))
	//return this.returns
}

func (this *ComposeOption[Type]) GetKey() []key.Key {

	return this.key
}

func (this *ComposeOption[Type]) GetValue(v container.Getter, suffix []any) (data *key.Result, ok bool, err error) {

	return this.key.Get(v, suffix)
}

//func (this *ComposeOption[Type]) GetKeyValue(v container.Getter, suffix []any) (data container.KeyValueGetter, ok bool, err error) {
//
//	return this.key.Get(v, suffix)
//
//}

func (this *ComposeOption[Type]) Validate(validator Type) error {

	return this.validator.Validate(validator)
}

func (this *ComposeOption[Type]) Convert(value any) (result Type, ok bool, err error) {

	return this.conversion.Convert(value)
}

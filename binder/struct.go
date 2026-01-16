package binder

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/function/function"
	"github.com/aeralia/http_binder/binder/field"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
	"github.com/gookit/goutil/arrutil"
)

type Struct[S any] struct {
	ComposeConversion[S]
	ComposeValidator[S]
	ComposeDefault[S]
	ComposeKey[S]

	types reflect.Type
	field []SetterT[S]
}

func NewStructX[S any](
	value *S,
	addressable []Addressable,
	opts ...Option[S],
) BinderT[S] {

	return function.OrPanic(NewStruct(value, addressable, opts...))
}

func NewStruct[S any](
	value *S,
	addressable []Addressable,
	opts ...Option[S],
) (BinderT[S], error) {

	rValue := reflect.ValueOf(value).Elem()
	Type := rValue.Type()
	//
	//Str, ok := node.NewStruct(Type)
	//if !ok {
	//	return nil, errors.New("type S must be a struct")
	//}

	if Type.Kind() != reflect.Struct {
		return nil, errors.New("type S must be a struct")

	}
	this := &Struct[S]{
		types: Type,
	}
	fields := field.Auto[S](Type)

	fieldAddress := map[string]field.Field[S]{}

	for _, f := range fields {

		address := f.Address(rValue)
		fieldAddress[TypeIdentifier(f.Type(), address)] = f

	}

	for i, a := range addressable {

		f, ok := fieldAddress[TypeIdentifier(a.Type(), a.Address())]
		if !ok {
			return nil, errors.New(fmt.Sprintf("index %d is not addressable", i))
		}

		this.field = append(this.field, NewFieldAdapter(f, a.Binder()))
	}

	this.field = slices.Clip(this.field)

	Options[S](opts).Apply(this)

	return this, nil
}

func (this *Struct[S]) ModifyConvertibleRecursive(modifier func([]conversion.Conversion) []conversion.Conversion) {

	this.ComposeConversion.ModifyConvertibleRecursive(modifier)

	for _, f := range this.field {
		f.ModifyConvertibleRecursive(modifier)
	}

	return

}

func (this *Struct[S]) ForParameter(param parameter.Parameter) (Setter, bool) {

	var key ComposeKey[S]
	var ok bool

	if len(this.ComposeKey.key) > 0 {

		key, ok = this.ComposeKey.ForParameter(param)
		if !ok {
			return nil, false
		}
	}

	fields := arrutil.Map(this.field, func(input SetterT[S]) (target SetterT[S], find bool) {

		result, oks := input.ForParameter(param)

		if !oks {
			return nil, false
		}
		return result.(SetterT[S]), true
	})

	if len(fields) == 0 {
		return nil, false
	}

	self := *this
	self.ComposeKey = key
	self.field = slices.Clip(fields)
	return &self, true
}

func (this *Struct[S]) SetValue(target *S, source container.Getter) (ok bool, err error) {

	var errs []error
	var oks bool

	for _, f := range this.field {

		ok, err = f.SetT(target, source)
		if err != nil {

			errs = append(errs, err)
			continue
		}

		oks = oks || ok
	}

	if len(errs) > 0 {
		return false, errors2.NewErrors(errs)
	}

	if oks {
		return true, this.Validate(*target)
	}

	return oks, nil
}

func (this *Struct[S]) SetT(target *S, source container.Getter) (ok bool, err error) {

	return this.ComposeKey.SetTo(target, source, this.SetValue)
}

func (this *Struct[S]) SetDefaultT(target *S) (bool, error) {

	if this.defaults != nil && !this.defaults.IsEmpty() {

		*target = this.defaults.TypedGet()

		return true, nil
	}

	var oks bool
	for _, f := range this.field {

		ok, err := f.SetDefaultT(target)
		if err != nil {
			return false, err
		}

		oks = oks || ok
	}

	return oks, nil
}

func (this *Struct[S]) Set(target any, source container.Getter) (ok bool, err error) {

	return SetTyped[S](this, target, source)
}

func (this *Struct[S]) SetDefault(target any) (bool, error) {

	return SetDefaultTyped[S](this, target)
}

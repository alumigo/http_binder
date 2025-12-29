package binder2

import (
	"errors"
	"reflect"
	"slices"
	"unsafe"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errorss"
	"github.com/aeralia/http_binder/binder2/binder2/field"
	"github.com/aeralia/value/container"
)

type Struct[T any] struct {
	types reflect.Type
	//field []*Direct[T]
	field []Setter

	*ComposeConversion[T /*, *Struct[T]*/]
	*ComposeValidator[T /*, *Struct[T]*/]
}

func NewStruct[T any](value *T, addressables []Addressable, opts ...OptT[T]) *Struct[T] {

	result, err := StructError(value, addressables, opts...)
	if err != nil {
		panic(err)
	}
	//result.returns = result
	return result
}

func StructError[T any](value *T, addressables []Addressable, opts ...OptT[T]) (*Struct[T], error) {

	rValue := reflect.ValueOf(value).Elem()
	Type := rValue.Type()
	if Type.Kind() != reflect.Struct {
		// TODO BETTER ERROR
		return nil, errors.New("value must be a struct")
	}
	result := &Struct[T]{
		types: Type,
	}
	//ptr := unsafe.Pointer(this.field)
	//_ = ptr

	fields := field.Auto[T](Type)

	_ = fields
	numField := rValue.NumField()

	fieldAddress := make(map[unsafe.Pointer]field.Field[T], numField)

	//rValue := reflect.ValueOf(value).Elem()
	for _, field := range fields {

		add := field.Address(rValue)
		fieldAddress[add] = field
		//r := add
		//_ = r
	}

	for _, addressable := range addressables {

		field, ok := fieldAddress[addressable.Address()]
		if !ok {
			return nil, errors.New("address not match")
		}
		//field.SetKey(addressable.GetKey())
		//field.SetSetter(addressable.Schema())
		result.field = append(result.field, field.WithSchema(addressable.Schema(), addressable.GetKey()))
	}

	//fields := make([]*lo.Entry[parameter.Parameter, reflect.StructField], 0, numField)
	//fieldAddress := make(map[unsafe.Pointer]reflect.StructField, numField)
	//for i := 0; i < Type.NumField(); i++ {
	//	//f := rValue.Field(i)
	//
	//	//addr := f.Addr().UnsafePointer()
	//	//param := parameter.Parameter(strconv.FormatUint(uint64(uintptr(f.Addr().UnsafePointer())), 10))
	//	//fieldAddress[addr] = Type.Field(i)
	//	//fields = append(fields, &lo.Entry[parameter.Parameter, reflect.StructField]{
	//	//	GetKey:   param,
	//	//	Value: Type.Field(i),
	//	//})
	//}

	result.ComposeConversion = &ComposeConversion[T /*, *Struct[T]*/]{
		//returns: result,
	}
	result.ComposeValidator = &ComposeValidator[T /*, *Struct[T]*/]{
		//returns: result,
	}

	//for _, addressable := range addressables {
	//	//824636339744
	//	//824636339744
	//	f, ok := fieldAddress[addressable.Address()]
	//	if !ok {
	//		// TODO BETTER ERROR
	//		return nil, errors.New("address not match")
	//	}
	//	//result.field = append(result.field, NewDirect[T](f, addressable.GetKey(), addressable.Schema()))
	//	//result.field[0].
	//	_ = f
	//	//result.Option(options...)
	//}

	//result.ComposeOption.children = lo.Map(result.field, func(item Setter, index int) Option {
	//	return item
	//	//return S
	//})

	OptsT[T](opts).Apply(result)

	result.field = slices.Clip(result.field)
	return result, nil
}

//func (this *Struct[Field]) OptionT(options ...OptT[Field]) {
//
//	OptionApplierT(this, options)
//}
//
//func (this *Struct[Field]) Option(options ...Opt) {
//
//	OptionApplier(this, options)
//}

func (this *Struct[Field]) AddConvertiblesRecursive(convertibles ...conversion.Convertible) {

	this.AddConvertibles(convertibles...)

	for _, f := range this.field {
		f.AddConvertiblesRecursive(convertibles...)
	}

}

//func (this *Struct[Field]) ForParameter(param parameter.Parameter) (Setter, bool) {
//
//	return this.TypedForParameter(param)
//}

func (this *Struct[Field]) Zero() (result Field) {

	return result
}

//func (this *Struct[T]) TypedForParameter(param parameter.Parameter) (Schema[T], bool) {
//
//	option, ok := this.ComposeOption.ForParameter(param)
//	if !ok {
//		return nil, false
//	}
//	self := *this
//	self.ComposeOption = option
//
//	self.field = arrutil.Map(this.field, func(input Setter) (setter Setter, ok bool) {
//
//		setter, ok = input.ForParameter(param)
//		return setter, ok
//	})
//
//	return &self, true
//}

func (this *Struct[T]) TypedSet(target *T, v container.Getter, suffix []any) (ok bool, err error) {

	var errs []error
	var oks bool

	for _, f := range this.field {

		ok, err = f.Set(target, v, suffix)
		if err != nil {

			errs = append(errs, err)
			continue
		}

		oks = oks || ok
	}

	return oks, errorss.NewErrors(errs)
}

func (this *Struct[T]) Set(c any, v container.Getter, suffix []any) (bool, error) {

	binderT, ok := c.(*T)
	if !ok {
		// TODO FIX
		panic("binder type error")
	}

	return this.TypedSet(binderT, v, suffix)
}

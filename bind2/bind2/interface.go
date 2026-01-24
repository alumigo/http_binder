package bind2

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Interface[T any] struct {
	*node.Interface

	//cc conversion.ConversionsT[T]

	validator.ValidatorsT[T]
	conversion.ConversionsT[T]
	ComposeIsSettableType[T]
	ComposeExecution
}

func NewInterface[T any](
	n node.Node,
	// options []Option,
) (Bind, bool, error) {

	asserted, ok := n.(*node.Interface)
	if !ok {
		return nil, false, nil
	}

	if reflect.TypeFor[T]() != asserted.Type() {
		return nil, false, nil
	}

	result := &Interface[T]{
		Interface: asserted,
	}

	return result, true, nil
}

func (this *Interface[T]) ApplyOption(options ...Option) error {

	return Options(options).Apply(this, nil)
}

func (this *Interface[T]) ApplyOptionsRecursively(options ...Option) error {

	return this.ApplyOption(options...)

}

// func (this *Interface[T]) AddValidators(conversions []conversion.Conversion) {
//
//		conv := conversion.ConversionsT[T]{}
//		conv.AddConversions(this.InterfaceReflect.Conversions)
//		conv.AddConversions(conversions)
//		this.InterfaceReflect.Conversions = conv.Conversions()
//
//		for _, nodeField := range this.fields {
//			nodeField.AddConversionsNested(conversions)
//		}
//	}

//func (this *Interface[T]) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//
//}

//func (this *Interface[T]) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//
//}

func (this *Interface[T]) AddConversions(conversions []conversion.Conversion) {

	//this.cc.AddConversions(conversions)

	this.ConversionsT.AddConversions(conversions)
	//this.Conversions = slices.Clip(arrutil.Filter(this.Conversions, func(v conversion.Conversion) bool {
	//	return this.Interface.Implement(reflect.TypeOf(v.Target()))
	//}))

	return
}

//func (this *Interface[T]) IsSettable(value any) bool {
//
//	return PointerTo(this.Type(), value)
//
//}

func (this *Interface[T]) SetT(rv *T, value container.Getter) (bool, error) {

	result, ok, err := this.ConvertT(value.Get())
	if err != nil {
		return false, err
	}
	//_ = a
	//var result T

	if ok {
		*rv = result

		err = this.ValidateT(result)
		if err != nil {
			return false, err
		}

		return true, nil

	}

	err = this.ValidateT(result)
	if err != nil {
		return false, err
	}

	return false, nil
}

func (this *Interface[T]) Set(rv any, value container.Getter) (bool, error) {

	return this.SetT(rv.(*T), value)
}

//func (this *Interface[T]) IsSettable(value any) (ok bool) {
//
//	_, ok = value.(*T)
//	return ok
//}

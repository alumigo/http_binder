package binder

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"github.com/gookit/goutil/arrutil"
)

type InterfaceReflect struct {
	*node.Interface

	//ComposeBase
	validators
	conversions

	ComposeExecution
}

func NewInterfaceReflect(n node.Node) (Bind, bool, error) {

	asserted, ok := n.(*node.Interface)
	if !ok {
		return nil, false, nil
	}

	result := &InterfaceReflect{
		Interface: asserted,
	}

	return result, true, nil
}

func (this *InterfaceReflect) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *InterfaceReflect) OptionRecursive(options ...node.Option) error {

	return this.Option(options...)

}

func (this *InterfaceReflect) Validate(target any) error {

	if len(this.validators) == 0 {
		return nil
	}

	//rv := reflect.ValueOf(target)
	return this.validators.Validate(target)
}

func (this *InterfaceReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
	this.conversions = slices.Clip(arrutil.Filter(this.conversions, func(v conversion.Conversion) bool {

		//target := v.Target()
		//tt := v.TargetType()
		//_ = tt
		//_ = target
		//abc := reflect.New(tt)
		//_ = abc
		//return this.Interface.Implement(reflect.TypeOf(target))
		return this.Interface.Implement(v.TargetType())
	}))
}

func (this *InterfaceReflect) Set(rv any, value container.Get) (bool, error) {

	result, ok, err := this.conversions.Convert(value.Get())
	if err != nil {
		return false, err
	}

	if !ok {
		result = value.Get()

		resultType := reflect.TypeOf(result)
		if !this.Interface.Implement(resultType) {
			return false, errors.NewType(this.Interface.Type(), resultType, nil)
		}
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	reflect.ValueOf(rv).Elem().Set(reflect.ValueOf(result))

	return true, nil
}

func (this *InterfaceReflect) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Interface.Type())

}

func (this *InterfaceReflect) ConcreteNode() node.Node {

	return this
}

//func (this *InterfaceReflect) Schema() schema.Schema {
//
//	//s := this.Interface.Schema()
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//return s
//
//	return schema.Schema{}
//}

package binder

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	//"github.com/aeralia/value/schema"
)

type ArrayReflect struct {
	*node.Array
	item Bind

	//ComposeBase
	validators
	conversions

	ComposeExecution
}

func NewArrayReflect(n node.Node) (Bind, bool, error) {

	asserted, ok := n.(*node.Array)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(asserted.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &ArrayReflect{
		Array: asserted,
		item:  bind,
	}

	return result, true, nil

}

func (this *ArrayReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
	this.conversions = slices.Clip(conversion.FilterType(this.conversions, this.Create()))
}

func (this *ArrayReflect) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}
func (this *ArrayReflect) OptionRecursive(options ...node.Option) error {

	err := this.Option(options...)
	if err != nil {
		return err
	}

	return this.item.OptionRecursive(options...)
}

func (this *ArrayReflect) Element() node.Node {

	return this.item
}

func (this *ArrayReflect) ConcreteNode() node.Node {

	return this
}

func (this *ArrayReflect) SetIterator(dest reflect.Value, value container.Get) (bool, error) {

	sourceKeyValue, srcOk := value.(container.MapGet)
	if !srcOk {
		return false, errors.NewTypeFromValue(sourceKeyValue, value, nil)
	}

	destElement := dest.Elem()
	targetLen := destElement.Len()

	closureArg := struct {
		errs   errors.Map
		isSet  bool
		values []reflect.Value
	}{
		errs: errors.Map{},
	}

	sourceKeyValue.Iterate(func(k any, v any) bool {

		//var i int
		i, ok := k.(int)
		if !ok {
			//closureArg.errs = append(closureArg.errs, errors.NewWithKey(k, errors.NewTypeFromValue(i, k, nil)))
			closureArg.errs[k] = errors.NewTypeFromValue(i, k, nil)
			return true
		}

		if i > targetLen {
			closureArg.errs[k] = errors.NewOutOfRange(targetLen, i)
			return false
		}

		var item container.Get
		item, ok = v.(container.Get)
		if !ok {
			closureArg.errs[k] = errors.NewTypeFromValue(item, v, nil)
			return true
		}

		var err error
		rValues := destElement.Index(i)
		ok, err = this.item.Set(rValues.Addr().Interface(), item)
		closureArg.values = append(closureArg.values, rValues)

		if err != nil {
			closureArg.errs[i] = err
			return true
		}
		if !ok {
			return true
		}

		closureArg.isSet = true
		return true
	})

	if len(closureArg.errs) > 0 {

		return false, closureArg.errs
	}

	err := this.Validate(dest.Interface())
	if err != nil {
		return false, err
	}

	if closureArg.isSet {

		// TODO CHeck if can be removed
		dest.Elem().Set(destElement)
	}

	return closureArg.isSet, nil
}

func (this *ArrayReflect) SetConverted(rv reflect.Value, value container.Get) (bool, error) {

	result, ok, err := this.conversions.Convert(value.Get())
	if err != nil {
		return false, err
	}
	if !ok {
		return this.SetIterator(rv, value)
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	rv.Elem().Set(reflect.ValueOf(result))
	return true, nil
}

func (this *ArrayReflect) Set(target any, value container.Get) (bool, error) {

	rv := reflect.ValueOf(target)

	if len(this.conversions) > 0 {

		return this.SetConverted(rv, value)
	}

	return this.SetIterator(rv, value)
}

func (this *ArrayReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

func (this *ArrayReflect) Validate(target any) error {

	if len(this.validators) == 0 {
		return nil
	}

	rv := reflect.ValueOf(target)
	return this.validators.Validate(rv.Elem().Interface())
}

//func (this *ArrayReflect) Schema() schema.Schema {
//
//	//s := this.Array.Schema()
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//element := this.item.Schema()
//	//s.Element = &element
//	//
//	//return s
//
//	return schema.Schema{}
//}

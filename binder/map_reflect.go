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

type MapReflect struct {
	*node.Map
	key  Bind
	item Bind

	ComposeBase
	ComposeExecution
}

func NewMapReflect(n node.Node) (Bind, bool, error) {

	asserted, ok := n.(*node.Map)
	if !ok {
		return nil, false, nil
	}

	m := &MapReflect{
		Map: asserted,
	}

	var err error

	m.item, ok, err = Auto(asserted.Element())
	if !ok || err != nil {
		return nil, ok, err
	}

	m.key, ok, err = Auto(asserted.Key())
	if !ok || err != nil {
		return nil, ok, err
	}

	return m, true, nil

}

func (this *MapReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
	this.conversions = slices.Clip(conversion.FilterType(this.conversions, this.Element().Create()))
}

func (this *MapReflect) Element() node.Node {

	return this.item
}

func (this *MapReflect) Key() node.Node {

	return this.key
}

func (this *MapReflect) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}
func (this *MapReflect) OptionRecursive(options ...node.Option) error {

	err := this.Option(options...)
	if err != nil {
		return err
	}

	err = this.item.OptionRecursive(options...)
	if err != nil {
		return err
	}

	return this.key.OptionRecursive(options...)
}

func (this *MapReflect) SetIteratorReflect(dest reflect.Value, source container.Get) (bool, error) {

	values := dest.Elem()

	if values.IsNil() {
		values = reflect.MakeMap(this.Map.Type())
	}

	sourceKeyValue, ok := source.(container.MapGet)
	if !ok {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	closureArg := struct {
		errs  errors.Map
		isSet bool
	}{
		errs: errors.Map{},
	}

	sourceKeyValue.Iterate(func(k any, v any) bool {

		var err error
		key := reflect.New(this.key.Type())

		{
			ok, err = this.key.Set(key.Interface(), container.NewValue(k))
			if err != nil {
				//closureArg.errs = append(closureArg.errs, errors.NewWithKey(key, err))
				closureArg.errs[key] = err
				return true
			}
			if !ok {
				return true
			}
		}

		ptrValue := reflect.New(this.item.Type())
		val := values.MapIndex(key.Elem())
		if val.IsValid() {
			ptrValue.Elem().Set(val)
		}

		{
			var value container.Get
			value, ok = v.(container.Get)
			if !ok {
				closureArg.errs[k] = errors.NewTypeFromValue(value, v, nil)
				return true
			}

			ok, err = this.item.Set(ptrValue.Interface(), value)
			if err != nil {
				//closureArg.errs = append(closureArg.errs, errors.NewWithKey(key, err))
				closureArg.errs[key] = err
				return true
			}
			if !ok {
				return true
			}
		}

		closureArg.isSet = true
		values.SetMapIndex(key.Elem(), ptrValue.Elem())
		return true
	})

	if len(closureArg.errs) > 0 {
		//return false, errors.NewErrors(closureArg.errs)
		return false, closureArg.errs
	}

	err := this.validators.Validate(values)
	if err != nil {
		return false, err
	}

	dest.Elem().Set(values)

	return closureArg.isSet, nil
}

func (this *MapReflect) ConcreteNode() node.Node {

	return this
}

func (this *MapReflect) SetConvertedReflect(rv reflect.Value, value container.Get) (bool, error) {

	result, ok, err := this.conversions.Convert(value.Get())
	if err != nil {
		return false, err
	}
	if !ok {
		return this.SetIteratorReflect(rv, value)
	}

	err = this.validators.Validate(result)
	if err != nil {
		return false, err
	}

	rv.Set(reflect.ValueOf(result))
	return true, nil
}

func (this *MapReflect) Set(target any, value container.Get) (bool, error) {

	rv := reflect.ValueOf(target)

	if len(this.conversions) > 0 {

		return this.SetConvertedReflect(rv, value)
	}

	return this.SetIteratorReflect(rv, value)

}

func (this *MapReflect) Validate(target any) error {

	if len(this.validators) == 0 {
		return nil
	}

	rv := reflect.ValueOf(target)
	return this.validators.Validate(rv.Elem().Interface())
}

func (this *MapReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

//func (this *MapReflect) Schema() schema.Schema {
//
//	//s := this.Map.Schema()
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//element := this.item.Schema()
//	//s.Element = &element
//	//
//	//key := this.key.Schema()
//	//s.Key = &key
//	//
//	//return s
//
//	return schema.Schema{}
//}

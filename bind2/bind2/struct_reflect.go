package bind2

import (
	"errors"
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

type structReflectField struct {
	Public bool
	Key    []string
	Field  Field
}
type StructReflect struct {
	node.StructNode

	//validator  []validator.Validator
	//conversion []conversion.Conversion

	validator.Validators
	conversion.Conversions

	fields         []*structReflectField
	hasPublicField bool
	//keys   map[string]int
	//keys [][]string
}

func NewStructReflect(
	n node.Node,
	options []Option,
) (Bind, bool, error) {

	structNode, ok := n.(node.StructNode)
	if !ok {
		return nil, false, nil
	}

	result := &StructReflect{
		StructNode: structNode,
		//fields:     make([]Field, 0, structNode.FieldLength()),
		//keys:       make(map[string]int),
	}

	for _, f := range structNode.Fields() {

		field, ok2, err := NewFieldReflect(f, options)
		if err != nil {
			return nil, false, err
		}
		if !ok2 {
			return nil, false, errors.New("unable to resolve nodeField")
		}

		pair := &structReflectField{
			Public: field.Field().IsExported(),
			Field:  field,
		}

		result.hasPublicField = result.hasPublicField || pair.Public

		result.fields = append(result.fields, pair)

	}

	//result.publicFields = lo.Map(result.fields)

	//result.keys = make([][]string, len(result.fields))

	//{ // apply option
	//	err := Options(options).Apply(result, nil)
	//	if err != nil {
	//		return nil, false, err
	//	}
	//
	//	for i, field := range result.fields {
	//
	//		err = Options(options).Apply(result, &lo.Entry[int, Field]{
	//			Key:   i,
	//			Value: field,
	//		})
	//
	//		if err != nil {
	//			return nil, false, err
	//		}
	//	}
	//}

	//for _, option := range options {
	//
	//	err := option(result, nil)
	//	if err != nil {
	//		return nil, false, err
	//	}
	//
	//	for i, field := range result.fields {
	//
	//		err = option(result, &lo.Entry[int, Field]{
	//			Key:   i,
	//			Value: field,
	//		})
	//
	//		if err != nil {
	//			return nil, false, err
	//		}
	//	}
	//}

	return result, true, result.ApplyOption(options)
}

func (this *StructReflect) ApplyOption(options []Option) error {

	err := Options(options).Apply(this, nil)
	if err != nil {
		return err
	}

	for i, field := range this.fields {

		if !field.Public {
			continue
		}

		err = Options(options).Apply(this, &lo.Entry[int, Field]{
			Key:   i,
			Value: field.Field,
		})

		if err != nil {
			return err
		}
	}

	return nil
}

func (this *StructReflect) AddConversions(conversions []conversion.Conversion) {

	this.Conversions.AddConversions(conversions)
	this.Conversions = slices.Clip(conversion.FilterType(this.Conversions, this.Create()))
}

func (this *StructReflect) AddConversionsNested(conversions []conversion.Conversion) {

	this.AddConversions(conversions)
	for _, field := range this.fields {
		if field.Public {
			field.Field.AddConversionsNested(conversions)
		}
	}
}

//SetTags(int, []string)
//Tags() map[string]int

func (this *StructReflect) SetKey(index int, keys []string) {

	//for _, key := range keys {
	//	this.keys[key] = index
	//}
	//
	//this.keys = maps.Clone(this.keys)
	//this.keys[index] = append(this.keys[index], keys...)

	if this.fields[index].Public {
		this.fields[index].Key = slices.Clip(append(this.fields[index].Key, keys...))
	}
}

//func (this *StructReflect)Key() map[string]int {
//
//	return this.keys
//}

func (this *StructReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)

}

//func (this *StructReflect) SetIterator(target reflect.Value, value container.Getter) (bool, error) {
//
//	sourceKeyValue, srcOk := value.(container.KeyValueGetter)
//	if !srcOk {
//		return false, errors2.NewTypeFromValue(sourceKeyValue, value, nil)
//	}
//
//	//iface := sourceKeyValue.Get()
//	//_ = iface
//
//	closureArg := struct {
//		errs  []error
//		settable bool
//	}{}
//	sourceKeyValue.Iterate(func(key any, getter container.Getter) bool {
//
//		i, ok := key.(string)
//		if !ok {
//			closureArg.errs = append(
//				closureArg.errs,
//				errors2.NewWithKey([]any{key}, errors2.NewTypeFromValue(i, key, nil)),
//			)
//			return true
//		}
//
//		var err error
//		var result int
//		result, ok = this.keys[i]
//		if !ok {
//			return true
//		}
//		ok, err = this.fields[result].SetIterator(target, getter)
//		if err != nil {
//			closureArg.errs = append(
//				closureArg.errs,
//				errors2.NewWithKey([]any{key}, errors2.NewTypeFromValue(i, key, nil)),
//			)
//			return true
//		}
//
//		closureArg.settable = closureArg.settable || ok
//		return true
//
//	})
//
//	//var oks bool
//	//
//	//for _, nodeField := range this.fields {
//	//
//	//	ok, err := nodeField.SetIterator(target, value)
//	//
//	//	if err != nil {
//	//		return false, err
//	//	}
//	//
//	//	oks = oks || ok
//	//}
//	if len(closureArg.errs) > 0 {
//
//		return false, errors2.NewErrors(closureArg.errs)
//	}
//	return closureArg.settable, nil
//}

func (this *StructReflect) SetIterator(target reflect.Value, value container.Getter) (bool, error) {

	sourceKeyValue, ok := value.(container.KeyValueGetter)
	if !ok {
		return false, errors2.NewTypeFromValue(sourceKeyValue, value, nil)
	}

	var oks bool
	var errs []error

	for _, field := range this.fields {

		if !field.Public || len(field.Key) == 0 {
			continue
		}

		var result container.Getter
		var tag string
		var err error

		for _, tag = range field.Key {

			result, ok, err = sourceKeyValue.GetItem(tag)
			if err != nil {
				errs = append(errs, errors2.NewWithKey([]any{tag}, err))
				break
			}
			if ok {
				break
			}
		}
		if !ok {
			continue
		}

		ok, err = field.Field.SetReflect(target, result)
		if err != nil {
			errs = append(errs, errors2.NewWithKey([]any{tag}, err))
			continue
		}

		oks = oks || ok
	}

	if len(errs) > 0 {
		return false, errors2.NewErrors(errs)
	}

	return oks, nil
}

func (this *StructReflect) SetConverted(rv reflect.Value, value container.Getter) (bool, error) {

	result, ok, err := this.Conversions.Convert(value.Get())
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

func (this *StructReflect) Set(target any, value container.Getter) (bool, error) {

	return this.SetReflect(reflect.ValueOf(target), value)

}

func (this *StructReflect) SetReflect(rv reflect.Value, value container.Getter) (bool, error) {

	if len(this.Conversions) > 0 {

		return this.SetConverted(rv, value)
	}

	return this.SetIterator(rv, value)

}

//func (this *StructReflect) SetDirect(rv reflect.Value, value container.Getter) (bool, error) {
//
//	result, ok, err := this.Conversions.Convert(value.Get())
//	if err != nil {
//		return false, err
//	}
//	if !ok {
//		return this.SetIterator(rv, value)
//	}
//
//	err = this.Validate(result)
//	if err != nil {
//		return false, err
//	}
//
//	rv.Elem().Set(reflect.ValueOf(result))
//	return true, nil
//}

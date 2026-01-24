package bind2

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

//	type structReflectField struct {
//		Public bool
//		Key    []string
//		Field  Field
//	}
type StructReflect struct {
	node.StructNode

	validator.Validators
	conversion.Conversions

	fields       []Field
	fieldPublics []Field
	//hasPublicField bool
	//keys map[int][]string
	keys [][]string //map[int][]string

	ComposeExecution
}

func NewStructReflect(
	n node.Node,
	// options []Option,
) (Bind, bool, error) {

	structNode, ok := n.(node.StructNode)
	if !ok {
		return nil, false, nil
	}

	result := &StructReflect{
		StructNode: structNode,
		//fieldPublics: map[int]Field{},
		//fields:     make([]Field, 0, structNode.FieldLength()),
		//keys: make(map[int][]string),
	}

	for _, nodeF := range structNode.Fields() {

		bindField, ok2, err := NewFieldReflect(nodeF /*, options*/)
		if err != nil {
			return nil, false, err
		}
		if !ok2 || bindField == nil {
			return nil, false, errors.New("unable to resolve nodeField")
		}

		//pair := &structReflectField{
		//	Public: bindField.Field().IsExported(),
		//	Field:  bindField,
		//}

		//result.hasPublicField = result.hasPublicField || pair.Public

		result.fields = append(result.fields, bindField)

		//if bindField.Field().IsExported() {
		//
		//	result.fieldPublics[i] = bindField
		//}

	}

	result.fields = slices.Clip(result.fields)
	result.fieldPublics = lo.Map(result.fields, func(item Field, index int) Field {

		if item.Field().IsExported() {
			return item
		}

		return nil
	})

	result.keys = make([][]string, len(result.fields))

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

	return result, true, nil
}

func (this *StructReflect) ApplyOptionsRecursively(options ...Option) error {

	err := this.ApplyOption(options...)
	if err != nil {
		return err
	}

	for _, field := range this.fieldPublics {

		if field == nil {
			continue
		}

		err = field.ApplyOptionsRecursively(options...)
		if err != nil {
			return err
		}
	}

	return err
}

func (this *StructReflect) ApplyOption(options ...Option) error {

	err := Options(options).Apply(this, nil)
	if err != nil {
		return err
	}

	for i, field := range this.fieldPublics {

		if field == nil {
			continue
		}

		err = Options(options).Apply(this, &lo.Entry[int, Field]{
			Key:   i,
			Value: field,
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

//func (this *StructReflect) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//	for _, field := range this.fields {
//		if field.Public {
//			field.Field.AddConversionsNested(conversions)
//		}
//	}
//}

//SetTags(int, []string)
//Tags() map[string]int

func (this *StructReflect) AddKey(index int, keys []string) {

	//for _, key := range keys {
	//	this.keys[key] = index
	//}
	//
	//this.keys = maps.Clone(this.keys)
	//this.keys[index] = append(this.keys[index], keys...)

	if len(this.fieldPublics) < index || this.fieldPublics[index] == nil {
		panic(errors2.NewArgument(fmt.Sprintf("no public field at index %d", index)))
	}

	//_, ok := this.fieldPublics[index]
	//if !ok {
	//	// TODO FIX PANIC
	//	panic(errors2.NewArgument(fmt.Sprintf("no public field at index %d", index)))
	//}

	this.keys[index] = slices.Clip(append(this.keys[index], keys...))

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

	for i, keys := range this.keys {

		if len(keys) == 0 {
			continue
		}

		//if !keys.Public || len(keys.Key) == 0 {
		//	continue
		//}

		var result container.Getter
		var tag string
		var err error

		for _, tag = range keys {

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

		ok, err = this.fieldPublics[i].SetReflect(target, result)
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

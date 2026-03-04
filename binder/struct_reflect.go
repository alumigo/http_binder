package binder

import (
	"errors"
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

type StructReflect struct {
	node.StructNode

	//validators  validator.Validators
	//conversions conversion.Conversions
	//ComposeBase
	validators
	conversions

	fields       []Field
	publicFields []Field
	//keys         [][]string

	ComposeExecution
}

func NewStructReflect(n node.Node) (Bind, bool, error) {

	structNode, ok := n.(node.StructNode)
	if !ok {
		return nil, false, nil
	}

	result := &StructReflect{
		StructNode: structNode,
	}

	for _, nodeF := range structNode.Fields(true) {

		bindField, ok2, err := NewFieldReflect(nodeF)
		if err != nil {
			return nil, false, err
		}
		if !ok2 || bindField == nil {
			return nil, false, errors.New("unable to resolve nodeField")
		}

		result.fields = append(result.fields, bindField)

	}

	result.fields = slices.Clip(result.fields)
	result.publicFields = lo.Map(result.fields, func(item Field, index int) Field {

		if item.Field().IsExported() {
			return item
		}

		return nil
	})

	//result.keys = make([][]string, len(result.fields))

	return result, true, nil
}

//func (this *StructReflect) OptionRecursive(visitor node.Option) (err error) {
//
//	err = visitor(this)
//	if err != nil {
//		return err
//	}
//
//	for _, field := range this.fields {
//		err = visitor(field)
//		if err != nil {
//			return err
//		}
//	}
//
//	return nil
//
//}

func (this *StructReflect) Option(visitors ...node.Option) error {

	return node.Observers(visitors).Observe(this)

	//err := node.Observers(options).Option(this)
	//if err != nil {
	//	return err
	//}

	//for i, field := range this.publicFields {
	//
	//	if field == nil {
	//		continue
	//	}
	//
	//	err = Options(options).Apply(this, &lo.Entry[int, Field]{
	//		Key:   i,
	//		Value: field,
	//	})
	//
	//	if err != nil {
	//		return err
	//	}
	//}

	//return nil
}

func (this *StructReflect) OptionRecursive(options ...node.Option) error {

	err := this.Option(options...)
	if err != nil {
		return err
	}

	for _, field := range this.fields {

		if field == nil {
			continue
		}

		err = field.OptionRecursive(options...)
		if err != nil {
			return err
		}
	}

	return err
}

func (this *StructReflect) ConcreteNode() node.Node {

	return this
}

func (this *StructReflect) FieldIndexes() (result []int) {

	for i, field := range this.publicFields {

		if field != nil {
			result = append(result, i)
		}
	}

	return
}

func (this *StructReflect) Fields(onlyExported bool) []node.Field {

	return lo.Map(this.FieldsBinder(onlyExported), func(item Field, index int) node.Field {
		return item
	})
}

func (this *StructReflect) FieldsBinder(onlyExported bool) []Field {

	fields := this.publicFields

	if onlyExported {
		fields = lo.Filter(fields, func(item Field, index int) bool {
			return item.Field().IsExported()
		})
	}

	return fields
}

func (this *StructReflect) Field(index int) node.Field {

	return this.FieldBinder(index)
}

func (this *StructReflect) FieldBinder(index int) Field {

	return this.fields[index]
}

func (this *StructReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
	this.conversions = slices.Clip(conversion.FilterType(this.conversions, this.Create()))
}

//func (this *StructReflect) SetFieldKey(key string, fieldIndex int) {
//
//	this.keys[key] = fieldIndex
//
//}
//
//func (this *StructReflect) GetFieldByKey(key string) (Field, bool) {
//
//	index, ok := this.keys[key]
//	if !ok {
//		return nil, false
//	}
//
//	return this.fields[index], true
//
//}

//func (this *StructReflect) SetFieldKey(index int, keys []string) {
//
//	if len(this.publicFields) < index || this.publicFields[index] == nil {
//		panic(errors2.NewArgument(fmt.Sprintf("no public field at index %d", index), nil))
//	}
//
//	//_, ok := this.publicFields[index]
//	//if !ok {
//	//	// TODO FIX PANIC
//	//	panic(errors2.NewArgument(fmt.Sprintf("no public field at index %d", index)))
//	//}
//
//	this.keys[index] = slices.Clip(append(this.keys[index], keys...))
//
//}

//func (this *StructReflect) GetFieldKey() [][]string {
//
//	return this.keys
//
//}

func (this *StructReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)

}

func (this *StructReflect) SetIterator(target reflect.Value, value container.Get) (bool, error) {

	sourceKeyValue, ok := value.(container.MapGet)
	if !ok {
		return false, errors2.NewTypeFromValue(sourceKeyValue, value, nil)
	}

	var oks bool
	errs := errors2.Map{}

	for i, pf := range this.publicFields {

		keys := pf.Names()

		if len(keys) == 0 {
			continue
		}

		var result container.Get

		var tag string
		var err error

		for _, tag = range keys {
			var item any
			item, ok, err = sourceKeyValue.GetItem(tag)
			if err != nil {
				//errs = append(errs, errors2.NewWithKey(tag, err))
				errs[tag] = err
				break
			}
			if ok {
				result, ok = item.(container.Get)
				if !ok {
					return false, errors2.NewTypeFromValue(sourceKeyValue, value, nil)
				}
				break
			}
		}

		field := this.publicFields[i]

		if !ok {

			err = field.ValidateReflect(target)
			if err != nil {
				//errs = append(errs, errors2.NewWithKey(tag, err))
				errs[tag] = err
			}

			//// validate zero value if no value is provided
			//if field.ValidatorLength() > 0 {
			//	err = field.ValidateReflect(target)
			//	if err != nil {
			//		//errs = append(errs, errors2.NewWithKey(tag, err))
			//		errs[tag] = err
			//	}
			//}

			continue
		}

		ok, err = field.SetReflect(target, result)
		if err != nil {
			//errs = append(errs, errors2.NewWithKey(tag, err))
			errs[tag] = err
			continue
		}

		oks = oks || ok
	}

	if len(errs) > 0 {
		return false, errs
		//return false, errors2.NewErrors(errs)
	}

	err := this.ValidateReflectValue(target.Elem())

	return oks && err == nil, err
}

func (this *StructReflect) SetConverted(rv reflect.Value, value container.Get) (bool, error) {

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

func (this *StructReflect) Set(target any, value container.Get) (bool, error) {

	return this.SetReflect(reflect.ValueOf(target), value)

}

//func (this *StructReflect) Schema() schema.Schema {
//
//	//s := this.StructNode.Schema()
//	//s.Fields = make(map[string]schema.Schema, len(this.publicFields))
//	//
//	//for i, keys := range this.keys {
//	//	for _, key := range keys {
//	//		s.Fields[key] = this.fields[i].Schema()
//	//	}
//	//}
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//return s
//
//	return schema.Schema{}
//}

func (this *StructReflect) SetReflect(rv reflect.Value, value container.Get) (bool, error) {

	if len(this.conversions) > 0 {

		return this.SetConverted(rv, value)
	}

	return this.SetIterator(rv, value)

}

func (this *StructReflect) Validate(target any) error {

	return this.validators.Validate(target)
}

func (this *StructReflect) ValidateReflectValue(rv reflect.Value) error {

	if len(this.validators) == 0 {
		return nil
	}

	return this.validators.Validate(rv.Interface())
}

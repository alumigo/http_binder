package binder

//
//import (
//	"errors"
//
//	"github.com/aeralia/http_binder/source"
//	"github.com/aeralia/value/container"
//	"github.com/samber/lo"
//)
//
//type BindInput[Field any, Container any] struct {
//	bind    func(*Container) *Field
//	factory func() Field
//
//	*Primitive[Field, Container]
//
//	Binders []Binder[Field]
//	//opt func() (source.Source, processor.Option[Field])
//}
//
//func NewBindInput[Field any, Container any](
//	bind func(*Container) *Field,
//	factory func() Field,
//	binder []Binder[Field],
//	src ...source.Source,
//) *BindInput[Field, Container] {
//
//	result := &BindInput[Field, Container]{
//		bind:    bind,
//		factory: factory,
//		Binders: binder,
//	}
//
//	result.Primitive = NewPrimitive[Field, Container](result, src)
//	return result
//
//}
//
//func (b *BindInput[Field, Container]) TypedForParameter(src source.Type) Binder[Container] {
//
//	base := b.Primitive.TypedForParameter(src)
//	if base == nil {
//		return nil
//	}
//
//	clone := *b
//	clone.Primitive = base
//	return &clone
//
//}
//
//func (b *BindInput[Field, Container]) Get(v container.Getter, defaults bool, suffix ...any) (Field, bool, error) {
//
//	var result Field
//	// conversion mode
//	if len(b.conversions) > 0 {
//
//		value, ok, err := b.Primitive.GetValue(v, suffix...)
//		if err != nil {
//			return result, false, err
//		}
//		if !ok {
//			if defaults {
//				return b.defaults.TypedGet(), b.defaults.IsSet(), nil
//			}
//			return result, false, nil
//		}
//
//		result, ok, err = b.conversions.Convert(value)
//		if err != nil {
//			return result, false, err
//		}
//		if ok {
//
//			//err = validator.NewSliceItem(b.item.GetValidators()).Validate(result)
//			//if err != nil {
//			//	return nil, false, err
//			//}
//
//			err = b.validators.Validate(result)
//			if err != nil {
//				return result, false, err
//			}
//
//		} else {
//
//			return result, false, errors.New("invalid value")
//		}
//
//		return result, true, nil
//
//	}
//
//	//data :=
//
//	var itemOks bool
//	b.factory()
//
//	//
//	//// iterate mode
//	//for i := 0; true; i++ {
//	//
//	//	cont, ok, err := b.binder.GetValue(v, i)
//	//	if err != nil {
//	//		return nil, false, err
//	//	}
//	//	if !ok {
//	//		break
//	//	}
//	//
//	//	value, itemOk, err := b.item.Get(cont, false, suffix...)
//	//	if err != nil {
//	//		return nil, false, err
//	//	}
//	//	if itemOk {
//	//		itemOks = true
//	//		result = append(result, value)
//	//	} else {
//	//		break
//	//	}
//	//}
//	//
//	//if !itemOks {
//	//	if defaults {
//	//		return b.defaults.TypedGet(), b.defaults.IsSet(), nil
//	//	}
//	//}
//
//	return result, itemOks, nil
//}
//
//func (b *BindInput[Field, Container]) SetField(field *Field, v container.Getter, defaults bool, suffix ...any) (ok bool, err error) {
//
//	data := field
//	if data == nil {
//		data = lo.ToPtr(b.factory())
//	}
//
//	cont, ok, err := b.Primitive.GetValue(v, suffix...)
//	if !ok || err != nil {
//		return ok, err
//	}
//
//	var itemOks bool
//	for _, item := range b.Binders {
//
//		itemOk, itemErr := item.Set(data, cont)
//		if itemErr != nil {
//			return false, err
//		}
//		itemOks = itemOks || itemOk
//	}
//
//	if itemOks {
//		*field = *data
//	}
//
//	return itemOks, nil
//
//}
//
//func (b *BindInput[Field, Container]) Set(c *Container, v container.Getter, suffix ...any) (ok bool, err error) {
//
//	return b.SetField(b.bind(c), v, true, suffix...)
//	data := b.bind(c)
//	if data == nil {
//		data = lo.ToPtr(b.factory())
//	}
//
//	cont, ok, err := b.Primitive.GetValue(v)
//	if !ok || err != nil {
//		return ok, err
//	}
//
//	var itemOks bool
//	for _, item := range b.Binders {
//
//		itemOk, itemErr := item.Set(data, cont, suffix...)
//		if itemErr != nil {
//			return false, err
//		}
//		itemOks = itemOks || itemOk
//	}
//
//	if itemOks {
//		*b.bind(c) = *data
//	}
//
//	return itemOks, nil
//
//	//
//	//var result Field
//	//result, ok, err = b.Get(v, true, suffix...)
//	//if !ok || err != nil {
//	//	return ok, err
//	//}
//	//
//	//target := b.bind(c)
//	//targetLength := len(*target)
//	//if targetLength == 0 {
//	//
//	//	*target = result
//	//
//	//} else {
//	//
//	//	derefTarget := *target
//	//
//	//	for i, item := range result {
//	//
//	//		if i < targetLength {
//	//			derefTarget[i] = item
//	//		} else {
//	//			derefTarget = append(derefTarget, item)
//	//		}
//	//	}
//	//
//	//	*target = derefTarget
//	//}
//	//
//	return
//}

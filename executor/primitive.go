package executor

//
//import (
//	"github.com/aeralia/number/number"
//	"github.com/aeralia/value/container"
//)
//
//type Primitive[Field number.Number | bool | string | rune, Container any] struct {
//	*Base[Field]
//	Binder func(*Container) *Field
//}
//
//func NewPrimitive[Field number.Number | bool | string | rune, Container any](
//	base *Base[Field],
//	binder func(*Container) *Field,
//) *Primitive[Field, Container] {
//
//	return &Primitive[Field, Container]{
//		Base:   base,
//		Binder: binder,
//	}
//}
//
////func (this *Primitive[T]) Set(dests any, v container.Getter, suffix ...any) error {
////
////	result, ok, err := this.Base.Get(v, suffix...)
////	if err != nil {
////		return err
////	}
////	if ok {
////		*dests.(*T) = result
////	}
////
////	return nil
////
////}
//
//func (b *Primitive[Field, Container]) Get(v container.Getter, defaults bool, suffix ...any) (result Field, ok bool, err error) {
//
//	var data container.Getter
//	data, ok, err = b.Base.sources.GetValue(v, suffix...)
//	if err != nil {
//		return
//	}
//	if !ok {
//		if defaults {
//			result, ok = b.Default()
//		}
//		return
//	}
//
//	result, err = b.ConvertT(data.Get())
//	if err != nil {
//		return
//	}
//
//	err = b.ValidateT(result)
//	if err != nil {
//		return
//	}
//
//	return
//}
//
//func (b *Primitive[Field, Container]) Set(c *Container, v container.Getter, suffix ...any) (ok bool, err error) {
//
//	var result Field
//	result, ok, err = b.Get(v, true, suffix...)
//	if !ok || err != nil {
//		return ok, err
//	}
//
//	*b.Binder(c) = result
//	return
//}

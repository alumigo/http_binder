package executor

//
//import (
//	"github.com/aeralia/http_binder/source"
//	"github.com/aeralia/value/container"
//)
//
//type Slice[T any] struct {
//	*Base[T]
//}
//
//func NewSlice[T any](
//	source source.Source,
//) *Slice[T] {
//
//	return &Slice[T]{
//		Base: NewBase[T](source),
//	}
//}
//
//func (this *Slice[T]) Set(dests any, v container.Getter, suffix ...any) error {
//
//	result, ok, err := this.Base.Get(v, suffix...)
//	if err != nil {
//		return err
//	}
//	if ok {
//		*dests.(*T) = result
//	}
//
//	return nil
//
//}

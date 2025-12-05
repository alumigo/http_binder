package option

//
//import (
//	"github.com/aeralia/http_binder/binder"
//	"github.com/aeralia/http_binder/source"
//	"github.com/aeralia/value/container"
//)
//
//type Primitive[T any] struct {
//	//Primitive *T
//	*Base[T, *Primitive[T]]
//}
//
//func NewPrimitive[T any](primitive *T, source ...source.Source) *Primitive[T] {
//
//	result := &Primitive[T]{
//		//Primitive: primitive,
//	}
//	result.Base = NewBase[T, *Primitive[T]](primitive, nil, source, result)
//	return result
//}
//
//func (this *Primitive[T]) Build(binder binder.Binder) (Option, bool, error) {
//
//	_, ok := binder.FilterAddress(this.Address())
//	return this, ok, nil
//}
//
//func (b *Primitive[T]) FilterAddress(u binder.Binder) (opt Option, ok bool) {
//
//	return b, b.Base.FilterAddress(u)
//}

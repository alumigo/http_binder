package option

//
//import "github.com/aeralia/number/number"
//
//type Default[T number.Number | bool | string | rune] struct {
//	Value T
//	//ZeroCompose[T]
//}
//
//func NewDefault[T number.Number | bool | string | rune](value T) *Default[T] {
//
//	return &Default[T]{
//		Value: value,
//	}
//}
//
//func (receiver *Default[T]) Flatten() []Option[T] {
//
//	return []Option[T]{receiver}
//}
//
//func (receiver *Default[T]) Initialize(data *Param[T]) error {
//
//	data.Data.Value = receiver.Value
//	return nil
//}

package option

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/http_binder/executor"
//)
//
//type GetConversion[T any] struct {
//	conversion.Conversions[T]
//}
//
//func NewConversion[T any](
//	conversions conversion.Conversions[T],
//) *GetConversion[T] {
//	return &GetConversion[T]{
//		Conversions: conversions,
//	}
//
//}
//
//func (this *GetConversion[T]) Apply(executor executor.Executor[T]) {
//
//	executor.AddConvertibles([]conversion.Convertible(this.Conversions))
//}
//
//func (this *GetConversion[T]) BeforeSet(data *Param[T]) error {
//
//	if !data.Raw.IsSet {
//		return nil
//	}
//
//	result, ok, err := this.Conversions.Convert(data.Raw.Value)
//	if ok && err == nil {
//		data.Raw.Value = result
//	}
//
//	return err
//}

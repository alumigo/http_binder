package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/errors/errorss"
//	"github.com/aeralia/http_binder/source"
//	"github.com/aeralia/value/container"
//	"github.com/samber/lo"
//)
//
//type Binders[Container any] []Binder[Container]
//
//func (this Binders[Container]) AppendConvertibles(convertibles []conversion.Convertible) {
//
//	for _, binder := range this {
//		binder.AppendConvertibles(convertibles)
//	}
//}
//func (this Binders[Container]) SetOption(options ...Opt) {
//
//	for _, binder := range this {
//		binder.SetOption(options...)
//	}
//}
//
//func (this Binders[Container]) ForType(Type source.Source) (Binder[Container], bool) {
//
//	results, ok := this.ForTypes(Type)
//	return Binder[Container](results), ok
//}
//
//func (this Binders[Container]) ForTypes(Type source.Source) (Binders[Container], bool) {
//
//	results := lo.Filter(this, func(item Binder[Container], _ int) bool {
//		return item.IsReceiving(Type)
//	})
//
//	return results, len(results) > 0
//}
//
//func (this Binders[Container]) Set(container *Container, v container.KeyValueGetter) (bool, error) {
//
//	var errs []error
//	oks := len(this) > 0
//
//	for _, binder := range this {
//
//		ok, err := binder.Set(container, v)
//		if err != nil {
//			errs = append(errs, err)
//		}
//
//		oks = ok && oks
//	}
//
//	if len(errs) > 0 {
//		return false, errorss.Errors(errs)
//	}
//
//	return true, nil
//}
//
//func (this Binders[Container]) IsReceiving(Type source.Source) bool {
//
//	for _, binder := range this {
//		if binder.IsReceiving(Type) {
//			return true
//		}
//	}
//
//	return false
//}

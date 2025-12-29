package option

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/http_binder/binder"
//	"github.com/aeralia/http_binder/source"
//)
//
//// import "github.com/samber/lo"
//type Options []Option
//
////func (this Options) Flatten() []Option {
////
////	return lo.FlatMap(this, func(item Option, index int) []Option {
////		return item.Flatten()
////	})
////}
//
//func (this Options) GetConvertibles(convertibles ...conversion.Convertible) Option {
//
//	for _, o := range this {
//		o.GetConvertibles(convertibles...)
//	}
//	return this
//}
//
//func (this Options) Source(convertibles ...source.Source) Option {
//
//	for _, o := range this {
//
//		o.Source(convertibles...)
//	}
//	return this
//}
//
//func (this Options) Build(b binder.Binder) (Option, bool, error) {
//
//	results, remainders := this.FilterBinder(b)
//	if len(remainders) == 0 {
//		return this, len(results) > 0, nil
//	}
//	//b.Address()
//	return nil, nil
//}
//
//func (this Options) FilterBinder(b binder.Binder) (results Options, remainder Options) {
//
//	results = make(Options, 0, len(this))
//	remainder = make(Options, 0, len(this))
//
//	for _, o := range this {
//
//		res, ok := o.FilterAddress(b)
//		if ok {
//			results = append(results, res)
//		} else {
//			remainder = append(remainder, o)
//		}
//
//	}
//
//	return results, remainder
//}
//
//func (this Options) FilterAddress(b binder.Binder) (Option, bool) {
//
//	results, _ := this.FilterBinder(b)
//	return results, len(results) > 0
//}

package source

import (
	"github.com/samber/lo"
)

//
//type OptionCallback struct {
//	Fn func(receiver *OptionReceiver)
//}
//
//func (this *OptionCallback) Apply(o *OptionReceiver) {
//	this.Fn(o)
//}
//
//func Query[K comparable](key ...K) OptionFn {
//
//	return &OptionCallback{
//
//		Fn: func(o *OptionReceiver) {
//
//			o.Type = append(o.Type, NewKeyValue(option.SourceQuery, lo.ToAnySlice(key)))
//		},
//	}
//
//}
//
//type OptionNil struct{}
//
//func (this *OptionNil) Apply(o *OptionReceiver) {
//
//}

func Query[K comparable](key ...K) Source {

	return NewKeyValue(
		SourceQuery,
		lo.ToAnySlice(key),
	)
}

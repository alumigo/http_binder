package source

import (
	"github.com/gookit/goutil/arrutil"
)

type BinderSources []BinderSource

func (receiver BinderSources) ForType(Type Source) (BinderSources, bool) {

	result := arrutil.Map(receiver, func(input BinderSource) (BinderSource, bool) {
		return input.ForType(Type)
	})

	return BinderSources(result), len(result) > 0
}

//
//func (receiver BinderSources) IsReceiving(Type Source) bool {
//
//	for _, binder := range receiver {
//		if binder.IsReceiving(Type) {
//			return true
//		}
//	}
//	return false
//}
//
//func (receiver BinderSources) Get(v container.Getter, suffix ...any) (container.Getter, bool, error) {
//
//	for _, binder := range receiver {
//
//		val, ok, err := binder.Get(v, suffix...)
//		if ok || err != nil {
//			return val, ok, err
//		}
//		continue
//		//return val, nil
//
//	}
//
//	return nil, false, nil
//}

package binder

//
//import (
//	"github.com/aeralia/errors/errors"
//	"github.com/aeralia/http_binder/parameter"
//	"github.com/aeralia/value/container"
//)
//
//type WrapBase[T any] struct {
//	ComposeKey[T]
//	Base[T]
//}
//
//func NewWrapBase[T any](
//	base Base[T],
//) *WrapBase[T] {
//	return &WrapBase[T]{
//		Base: base,
//	}
//}
//
//func (this *WrapBase[T]) ForParameter(param parameter.Parameter) (BinderT[T], bool) {
//
//	var key ComposeKey[T]
//	var ok bool
//
//	if len(this.ComposeKey.key) > 0 {
//
//		key, ok = this.ComposeKey.ForParameter(param)
//		if !ok {
//			return nil, false
//		}
//	} else {
//
//		var binder BinderT[T]
//		binder, ok = this.Base.(BinderT[T])
//		_ = binder
//	}
//
//	return &WrapBase[T]{
//		ComposeKey: key,
//		Base:       this.Base,
//	}, true
//}
//
//func (this *WrapBase[T]) SetT(target *T, source container.Getter) (ok bool, err error) {
//
//	if len(this.key) == 0 {
//
//		return this.Base.SetT(target, source)
//	}
//
//	var result container.Getter
//
//	for _, k := range this.key {
//
//		result, ok, err = k.Get(source)
//		if err != nil {
//			return ok, errors.NewWithKeySkipEmpty(k.Keys(), err)
//		}
//		if !ok {
//			continue
//		}
//
//		ok, err = this.Base.SetT(target, result)
//		if err != nil {
//
//			return ok, errors.NewWithKeySkipEmpty(k.Keys(), err)
//		}
//
//		return ok, nil
//	}
//
//	return
//}
//
//func (this *WrapBase[T]) Set(target any, source container.Getter) (ok bool, err error) {
//
//	return SetTyped[T](this, target, source)
//}
//
//func (this *WrapBase[T]) SetDefault(target any) (bool, error) {
//
//	return SetDefaultTyped[T](this, target)
//}

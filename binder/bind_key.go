package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	errors2 "github.com/aeralia/errors/errors"
//	"github.com/aeralia/value/container"
//	"github.com/gookit/goutil/arrutil"
//)
//
//type BindKey[Field, Container any] struct {
//	conversion.conversions[Field]
//	Source        StdBinderSource
//	BinderSources Binder[Container]
//}
//
//func NewBindKey[Field, Container any](
//	options ...Binder[Container],
//) *BindKey[Field, Container] {
//
//	fn := &BindKey[Field, Container]{
//		BinderSources: Binders[Container](options),
//	}
//	//fn.SetOption(options...)
//
//	return fn
//}
//
//func (this *BindKey[Field, Container]) SetOption(options ...Opt) {
//
//	opt := &OptReceiver{}
//	for _, option := range options {
//		option(opt)
//	}
//
//	this.AppendConvertibles(opt.conversions)
//	//this.BinderSources = StdBinderSource{}
//	//this.BinderSources = append(this.BinderSources, opt.Keys...)
//}
//
//func (this *BindKey[Field, Container]) AppendConvertibles(conversions []conversion.Convertible) {
//
//	this.conversions = this.conversions.AppendConvertibles(conversions)
//}
//
//func (this *BindKey[Field, Container]) IsReceiving(reflectType Source) bool {
//
//	return true
//
//}
//
//func (this *BindKey[Field, Container]) ForType(reflectType Source) (Binder[Container], bool) {
//
//	//return this, true
//	result, ok := this.BinderSources.ForType(reflectType)
//	if !ok {
//		return nil, false
//	}
//
//	return &BindKey[Field, Container]{
//		BinderSources: result,
//		conversions:   arrutil.CloneSlice(this.conversions),
//		//Fn:            this.Fn,
//	}, true
//}
//
//func (this *BindKey[Field, Container]) Set(container *Container, v value.KeyValueGetter) (bool, error) {
//
//	result := this.BinderSources.Get(v)
//	if !result.Valid() {
//
//		err, _ := result.(error)
//
//		if err != nil {
//			return false, err
//		}
//
//		return false, nil
//	}
//
//	{
//		rawValue := result.Get()
//
//		val, ok, err := this.conversions.Convert(rawValue)
//
//		if err != nil {
//			return false, err
//		}
//
//		if !ok {
//			return false, errors2.NewTypeFromValue(*new(Field), rawValue, nil)
//		}
//
//		this.Fn(container, val)
//		return true, nil
//	}
//}

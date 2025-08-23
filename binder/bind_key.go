package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	errors2 "github.com/aeralia/errors/errors"
//	"github.com/aeralia/value/value"
//	"github.com/gookit/goutil/arrutil"
//)
//
//type BindKey[Field, Container any] struct {
//	conversion.Conversions[Field]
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
//	this.AddConvertibles(opt.Conversions)
//	//this.BinderSources = StdBinderSource{}
//	//this.BinderSources = append(this.BinderSources, opt.Keys...)
//}
//
//func (this *BindKey[Field, Container]) AddConvertibles(conversions []conversion.Convertible) {
//
//	this.Conversions = this.Conversions.AddConvertibles(conversions)
//}
//
//func (this *BindKey[Field, Container]) IsReceiving(Type Source) bool {
//
//	return true
//
//}
//
//func (this *BindKey[Field, Container]) ForType(Type Source) (Binder[Container], bool) {
//
//	//return this, true
//	result, ok := this.BinderSources.ForType(Type)
//	if !ok {
//		return nil, false
//	}
//
//	return &BindKey[Field, Container]{
//		BinderSources: result,
//		Conversions:   arrutil.CloneSlice(this.Conversions),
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
//		val, ok, err := this.Conversions.Convert(rawValue)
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

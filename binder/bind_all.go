package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	errors2 "github.com/aeralia/errors/errors"
//	"github.com/aeralia/http_binder/source"
//	"github.com/aeralia/value/container"
//	"github.com/gookit/goutil/arrutil"
//)
//
//type BindFn[Field, Container any] struct {
//	conversion.Conversions[Field]
//	Fn            func(*Container) *Field
//	BinderSources BinderSource
//}
//
//func NewBindFn[Field, Container any](
//	bind func(*Container) *Field,
//	options ...BinderSource,
//) *BindFn[Field, Container] {
//
//	fn := &BindFn[Field, Container]{
//		Fn:            bind,
//		BinderSources: BinderSources(options),
//	}
//	//fn.SetOption(options...)
//
//	return fn
//}
//
//func (this *BindFn[Field, Container]) SetOption(options ...Opt) {
//
//	opt := &OptReceiver{}
//	for _, option := range options {
//		option(opt)
//	}
//
//	this.AppendConvertibles(opt.Conversions)
//	//this.BinderSources = KeyValue{}
//	//this.BinderSources = append(this.BinderSources, opt.Keys...)
//}
//
//func (this *BindFn[Field, Container]) AppendConvertibles(conversions []conversion.Convertible) {
//
//	this.Conversions = this.Conversions.AppendConvertibles(conversions)
//}
//
//func (this *BindFn[Field, Container]) IsReceiving(Type source.Source) bool {
//
//	return true
//
//}
//
//func (this *BindFn[Field, Container]) ForType(Type source.Source) (Binder[Container], bool) {
//
//	//return this, true
//	result, ok := this.BinderSources.ForType(Type)
//	if !ok {
//		return nil, false
//	}
//
//	return &BindFn[Field, Container]{
//		BinderSources: BinderSources{
//			result,
//		},
//		Conversions: arrutil.CloneSlice(this.Conversions),
//		Fn:          this.Fn,
//	}, true
//}
//
//func (this *BindFn[Field, Container]) Set(container *Container, v container.KeyValueGetter) (bool, error) {
//
//	result, err := this.BinderSources.Get(v)
//	if err != nil {
//		panic(err)
//	}
//	//if !result.Valid() {
//	//
//	//	err, _ := result.(error)
//	//
//	//	if err != nil {
//	//		return false, err
//	//	}
//	//
//	//	return false, nil
//	//}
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
//		dest := this.Fn(container)
//
//		*dest = val
//		return true, nil
//	}
//}

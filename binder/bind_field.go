package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	errors2 "github.com/aeralia/errors/errors"
//	"github.com/aeralia/value/container"
//	"github.com/gookit/goutil/arrutil"
//)
//
//type BindField[Field, Container any] struct {
//	BinderSources
//	conversion.conversions[Field]
//	Fn func(*Container, Field)
//}
//
//func NewBindField[Field, Container any](bind func(*Container, Field), options ...Opt) *BindField[Field, Container] {
//
//	fn := &BindField[Field, Container]{
//		Fn: bind,
//	}
//	fn.SetOption(options...)
//
//	return fn
//}
//
//func (this *BindField[Field, Container]) SetOption(options ...Opt) {
//
//	opt := &OptReceiver{}
//	for _, option := range options {
//		option(opt)
//	}
//
//	this.AppendConvertibles(opt.conversions)
//	this.BinderSources = append(this.BinderSources, opt.Keys...)
//}
//
//func (this *BindField[Field, Container]) AppendConvertibles(conversions []conversion.Convertible) {
//
//	this.conversions = this.conversions.AppendConvertibles(conversions)
//}
//
//func (this *BindField[Field, Container]) IsReceiving(reflectType Source) bool {
//
//	return this.BinderSources.IsReceiving(reflectType)
//
//}
//
//func (this *BindField[Field, Container]) ForType(reflectType Source) (Binder[Container], bool) {
//
//	result, ok := this.BinderSources.ForType(reflectType)
//	if !ok {
//		return nil, false
//	}
//
//	return &BindField[Field, Container]{
//		BinderSources: BinderSources{
//			result,
//		},
//		conversions: arrutil.CloneSlice(this.conversions),
//		Fn:          this.Fn,
//	}, true
//}
//
//func (this *BindField[Field, Container]) Set(container *Container, v value.KeyValueGetter) (bool, error) {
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

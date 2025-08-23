package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	errors2 "github.com/aeralia/errors/errors"
//	"github.com/aeralia/value/value"
//	"github.com/gookit/goutil/arrutil"
//)
//
//type BindField[Field, Container any] struct {
//	BinderSources
//	conversion.Conversions[Field]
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
//	this.AddConvertibles(opt.Conversions)
//	this.BinderSources = append(this.BinderSources, opt.Keys...)
//}
//
//func (this *BindField[Field, Container]) AddConvertibles(conversions []conversion.Convertible) {
//
//	this.Conversions = this.Conversions.AddConvertibles(conversions)
//}
//
//func (this *BindField[Field, Container]) IsReceiving(Type Source) bool {
//
//	return this.BinderSources.IsReceiving(Type)
//
//}
//
//func (this *BindField[Field, Container]) ForType(Type Source) (Binder[Container], bool) {
//
//	result, ok := this.BinderSources.ForType(Type)
//	if !ok {
//		return nil, false
//	}
//
//	return &BindField[Field, Container]{
//		BinderSources: BinderSources{
//			result,
//		},
//		Conversions: arrutil.CloneSlice(this.Conversions),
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

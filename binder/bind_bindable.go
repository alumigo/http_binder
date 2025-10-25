package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	errors2 "github.com/aeralia/errors/errors"
//	"github.com/aeralia/http_binder/source"
//	"github.com/aeralia/value/container"
//	"github.com/gookit/goutil/reflects"
//)
//
//type BindBindable[Field Bindable[Field], Container any] struct {
//	//conversion.Conversions[Field]
//	Factory func() Field
//	Fn      func(*Container) *Field
//	Val     Binder[Field]
//	//Properties []Binder[Field]
//	Binder BinderSource
//}
//
//func NewBindBindable[Field Bindable[Field], Container any](
//	factory func() Field,
//	//bind func(*Container, Field),
//	Fn func(*Container) *Field,
//	binder BinderSource,
//
//	// options ...Opt,
//) *BindBindable[Field, Container] {
//
//	fn := &BindBindable[Field, Container]{
//		Fn:      Fn,
//		Factory: factory,
//		Val:     Binders[Field](factory().Binder()),
//		//Factory: factory,
//		Binder: binder,
//	}
//
//	//fn.Properties = factory().Binder()
//	//fn.SetOption(options...)
//
//	return fn
//}
//
//func (this *BindBindable[Field, Container]) AppendConvertibles(conversions []conversion.Convertible) {
//
//	this.Val.AppendConvertibles(conversions)
//	//convs := this.conversions.AppendConvertibles(conversions)
//	//this.conversions = convs
//	//for _, property := range this.Properties {
//	//	property.AppendConvertibles(conversions)
//	//}
//}
//
//func (this *BindBindable[Field, Container]) SetOption(options ...Opt) {
//
//	//this.Val.SetOption(options...)
//}
//
//func (this *BindBindable[Field, Container]) IsReceiving(Type source.Source) bool {
//
//	return this.Binder.IsReceiving(Type) && this.Val.IsReceiving(Type)
//
//}
//
//func (this *BindBindable[Field, Container]) ForType(Type source.Source) (Binder[Container], bool) {
//
//	val, ok := this.Binder.ForType(Type)
//	if !ok {
//		return nil, false
//	}
//
//	properties, ok := this.Val.ForType(Type)
//	if !ok {
//		return nil, false
//	}
//
//	return &BindBindable[Field, Container]{
//		//conversions: this.conversions,
//		Factory: this.Factory,
//		Val:     properties,
//		Binder:  val,
//		Fn:      this.Fn,
//	}, true
//
//	//return this, true
//}
//
//func (this *BindBindable[Field, Container]) Set(cont *Container, v container.KeyValueGetter) (bool, error) {
//
//	var field Field
//
//	target := this.Fn(cont)
//
//	//rValue := reflect.ValueOf(*target)
//	//reflectValue := rValue.Interface()
//
//	//assingnDefault := true
//	if target != nil && !reflects.ValueOf(*target).IsZero() {
//
//		//zero := reflects.ValueOf(*target).IsZero()
//
//		field = *target
//		//assingnDefault = false
//		//_ = zero
//	} else {
//
//		field = this.Factory()
//		*target = field
//	}
//	//_ = rValue
//	//_ = reflectValue
//
//	//var field := lo.ToPtr(this.Factory())
//
//	data, err := this.Binder.Get(v)
//	if err != nil {
//		return false, err
//	}
//
//	assertedValue, ok := data.(container.KeyValueGetter)
//	if !ok {
//		return false, errors2.NewTypeFromValue(*new(Field), data.Get(), nil)
//	}
//
//	//binder := Binders[Field](field.Binder())
//	//binder.AppendConvertibles(this.Convertible())
//
//	ok, err = this.Val.Set(&field, assertedValue)
//	if !ok || err != nil {
//		return ok, err
//	}
//
//	*target = field
//	//ptrTarget := &target
//	//*ptrTarget = &field
//	//this.Val.Fn(cont, *field)
//
//	return ok, err
//}

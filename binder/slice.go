package binder

//
//import (
//	"errors"
//
//	"github.com/aeralia/http_binder/source"
//	"github.com/aeralia/validator/validator"
//	"github.com/aeralia/value/container"
//)
//
//type slice[Field, Container any] struct {
//	bind func(*Container) *[]Field
//	item BinderOption[Field, Field]
//	*Primitive[[]Field, Container]
//	//opt func() (source.Source, processor.Option[Field])
//}
//
//func NewSlice[Field, Container any](
//	bind func(*Container) *[]Field,
//	item BinderOption[Field, Field],
//	src ...source.Source,
//) *slice[Field, Container] {
//
//	result := &slice[Field, Container]{
//		bind: bind,
//		item: item,
//	}
//
//	result.Primitive = NewPrimitive[[]Field, Container](result, src)
//	return result
//
//}
//
////func (b *slice[Field, Container]) AddSource(sources ...source.Source) Binder[Container] {
////
////	b.Primitive.AddSource(sources...)
////	return b
////}
////
////func (b *slice[Field, Container]) AddConvertible(convertible ...conversion.Convertible) Binder[Container] {
////
////	c := conversion.Conversions[[]Field]{}
////
////	b.AddConversion(c.AddConvertibles(convertible)...)
////	return b
////}
////
////func (b *slice[Field, Container]) AddConversion(conversion ...conversion.GetConversion[[]Field]) Binder[Container] {
////
////	b.Primitive.AddConversion(conversion...)
////	return b
////}
//
////func (b *slice[Field, Container]) AddOption(opts ...Option[Field]) Binder[Container] {
////
////	b.AddOption(opts...)
////	return b
////}
//
////func (b *slice[Field, Container]) SetDefaults(def Field) Binder[Container] {
////
////	b.SetDefaults(def)
////	return b
////}
////
////func (b *slice[Field, Container]) SetValidators(validators ...validator.Validator[Field]) Binder[Container] {
////
////	b.SetValidators(validators...)
////	return b
////}
//
//func (b *slice[Field, Container]) TypedForParameter(src source.Type) Binder[Container] {
//
//	base := b.Primitive.TypedForParameter(src)
//	if base == nil {
//		return nil
//	}
//
//	clone := *b
//	clone.Primitive = base
//	return &clone
//
//	//sources := lo.Filter(b.sources, func(item source.Source, index int) bool {
//	//	return item.Source() == src
//	//})
//	//
//	//if len(sources) == 0 {
//	//	return nil
//	//}
//
//}
//
//func (b *slice[Field, Container]) SetFieldConversion(field *[]Field, v container.Getter, suffix ...any) (ok bool, err error) {
//
//	var value container.Getter
//	{
//		value, ok, err = b.Primitive.GetValue(v, suffix...)
//		if !ok || err != nil {
//			return
//		}
//	}
//
//	var result []Field
//	{
//		result, ok, err = b.conversions.Convert(value)
//		if !ok || err != nil {
//			return
//		}
//	}
//
//	err = validator.NewSliceItem(b.item.GetValidators()).Validate(result)
//	if err != nil {
//		return false, err
//	}
//
//	err = b.validators.Validate(result)
//	if err != nil {
//		return false, err
//	}
//
//	*field = result
//
//	return
//}
//
//func (b *slice[Field, Container]) SetFieldIterate(field *[]Field, v container.Getter, suffix ...any) (ok bool, err error) {
//
//	var cont container.Getter
//	cont, ok, err = b.binder.GetValue(v)
//	if !ok || err != nil {
//		return
//	}
//
//	deref := *field
//	var itemOks bool
//
//	for i := 0; true; i++ {
//
//		Append := true
//		var item *Field
//		if len(deref) > i {
//			Append = false
//			item = &deref[i]
//		} else {
//			item = new(Field)
//		}
//
//		ok, err = b.item.SetField(item, cont, false, append([]any{i}, suffix...)...)
//		if err != nil {
//			return false, err
//		}
//		if !ok {
//			break
//		}
//		itemOks = true
//		if Append {
//			deref = append(deref, *item)
//		}
//	}
//
//	if itemOks {
//		*field = deref
//	}
//
//	return
//}
//func (b *slice[Field, Container]) SetField(field *[]Field, v container.Getter, defaults bool, suffix ...any) (ok bool, err error) {
//
//	//var itemOks bool
//	//var result []Field
//	// conversion mode
//	if len(b.conversions) > 0 {
//		ok, err = b.SetFieldConversion(field, v, suffix...)
//		if ok || err != nil {
//
//			return
//		}
//	}
//
//	ok, err = b.SetFieldIterate(field, v, suffix...)
//	if ok || err != nil {
//
//		return
//	}
//
//	var def []Field
//	def, ok = b.defaults.TypedGet(), b.defaults.IsSet()
//	if !ok {
//		return
//	}
//
//	err = validator.NewSliceItem(b.item.GetValidators()).Validate(def)
//	if err != nil {
//		return
//	}
//	*field = def
//
//	return
//}
//
//func (b *slice[Field, Container]) Get(v container.Getter, defaults bool, suffix ...any) ([]Field, bool, error) {
//
//	var result []Field
//	// conversion mode
//	if len(b.conversions) > 0 {
//
//		value, ok, err := b.Primitive.GetValue(v, suffix...)
//		if err != nil {
//			return nil, false, err
//		}
//		if !ok {
//			if defaults {
//				return b.defaults.TypedGet(), b.defaults.IsSet(), nil
//			}
//			return nil, false, nil
//		}
//
//		result, ok, err = b.conversions.Convert(value)
//		if err != nil {
//			return nil, false, err
//		}
//		if ok {
//
//			err = validator.NewSliceItem(b.item.GetValidators()).Validate(result)
//			if err != nil {
//				return nil, false, err
//			}
//
//			err = b.validators.Validate(result)
//			if err != nil {
//				return nil, false, err
//			}
//
//		} else {
//
//			return nil, false, errors.New("invalid value")
//		}
//
//		return result, true, nil
//
//	}
//
//	var itemOks bool
//
//	// iterate mode
//	for i := 0; true; i++ {
//
//		cont, ok, err := b.binder.GetValue(v, i)
//		if err != nil {
//			return nil, false, err
//		}
//		if !ok {
//			break
//		}
//
//		_ = cont
//		break
//
//		//value, itemOk, err := b.item.Get(cont, false, suffix...)
//		//if err != nil {
//		//	return nil, false, err
//		//}
//		//if itemOk {
//		//	itemOks = true
//		//	result = append(result, value)
//		//} else {
//		//	break
//		//}
//	}
//
//	if !itemOks {
//		if defaults {
//			return b.defaults.TypedGet(), b.defaults.IsSet(), nil
//		}
//	}
//
//	return result, itemOks, nil
//}
//
//func (b *slice[Field, Container]) Set(c *Container, v container.Getter, suffix ...any) (ok bool, err error) {
//
//	return b.SetField(b.bind(c), v, true, suffix...)
//
//	var result []Field
//	result, ok, err = b.Get(v, true, suffix...)
//	if !ok || err != nil {
//		return ok, err
//	}
//
//	target := b.bind(c)
//	targetLength := len(*target)
//	if targetLength == 0 {
//
//		*target = result
//
//	} else {
//
//		derefTarget := *target
//
//		for i, item := range result {
//
//			if i < targetLength {
//				derefTarget[i] = item
//			} else {
//				derefTarget = append(derefTarget, item)
//			}
//		}
//
//		*target = derefTarget
//	}
//
//	return
//}
//
////
////import (
////	"github.com/aeralia/conversion/conversion"
////	errorss2 "github.com/aeralia/errors/errorss"
////	"github.com/aeralia/http_binder/processor"
////	"github.com/aeralia/http_binder/source"
////	"github.com/aeralia/value/container"
////	errors3 "github.com/aeralia/value/errors"
////	"github.com/gookit/goutil/arrutil"
////)
////
////type slice[Field any] struct {
////	field    *[]Field
////	b        BinderGet[Field]
////	optionFn func() source.OptionFn
////	options  *source.Option[Field]
////}
////
////func NewSlice[Field any](
////	bind *[]Field,
////	value BinderGet[Field],
////	processor func() source.OptionFn,
////) *slice[Field] {
////
////	//NewSlice[Field]()
////
////	fn := &slice[Field]{
////		field:    bind,
////		optionFn: processor,
////		b:        value,
////		//Option: source.Option[Field]{
////		//	Source:      source,
////		//	Conversions: conversions,
////		//},
////		//optionFn: optionFn[Field]{
////		//	optionFn: processor,
////		//},
////	}
////
////	return fn
////}
////
//////func (this *slice[Field]) IsReceiving(Type source.Source) bool {
//////
//////	return true
//////
//////}
////
//////func (this *slice[Field]) Initialize() {
//////
//////	//this.value.Initialize(cov)
//////}
////
////func (this *slice[Field]) Initialize(Type processor.Source, convertibles conversion.GetConvertibles) (result []Binder) {
////
////	options := source.NewOptionReceiver(this.optionFn())
////
////	sources, converts, ok := options.TypedForParameter(Type)
////	if !ok {
////		return nil
////	}
////
////	conversions := conversion.Conversions[Field]{}
////	conversions = conversions.AddConvertibles(converts)
////	conversions = conversions.AddConvertibles(convertibles)
////	conversions = arrutil.CloneSlice(conversions)
////
////	for _, src := range sources {
////
////		subBinders := this.b.Initialize(
////			src.Source(),
////			convertibles,
////		)
////
////		for _, subBinder := range subBinders {
////
////			result = append(result, &slice[Field]{
////				field: nil,
////				b:     subBinder.(BinderGet[Field]),
////				options: &source.Option[Field]{
////					Conversions: conversions,
////					Source:      src,
////				},
////			})
////		}
////	}
////
////	return result
////
////	//return lo.FlatMap(sources, func(item source.BinderSource, _ int) []Binder {
////	//
////	//	return lo.Map(subBinders, func(item Binder, _ int) Binder {
////	//
////	//		return &slice[Field]{
////	//			field: nil,
////	//			b:     this.b,
////	//			options: &source.Option[Field]{
////	//				Conversions: conversions,
////	//				Source:      item,
////	//			},
////	//		}
////	//	})
////	//})
////
////	//
////	//switch asserted := any(this.optionFn).(type) {
////	//case Opt1:
////	//	this.Option.Source = asserted()
////	//case Opt2[Field]:
////	//	this.Option.Source, this.Option.Conversions = asserted()
////	//}
////	//
////	//this.optionFn = nil
////
////}
////
//////func (this *slice[Field]) Initialize() {
//////
//////	this.optionFn = this.optionFactory()
//////}
////
////func (this *slice[Field]) TypedForParameter(Type processor.Source) (Binder, bool) {
////
////	//result, ok := this.Source.TypedForParameter(Type)
////	//if !ok {
////	return nil, false
////	//}
////
////	//return NewSlice[Field](nil, result, this.Conversions, result.(BinderGet[Field])), true
////}
////
////func (this *slice[Field]) SetTo(dest *[]Field, v container.KeyValueGetter, suffix ...any) (_ bool, _ error) {
////
////	currentLength := len(*dest)
////	destVal := *dest
////
////	var errs errorss2.Errors
////	oks := false
////
////	for i := 0; true; i++ {
////
////		var value Field
////		if i < currentLength {
////			value = destVal[i]
////		}
////
////		ok, err := this.b.SetTo(&value, v, i)
////		if err != nil {
////			errs = append(errs, errors3.NewInvalidAtKey(i, err))
////		}
////		if !ok {
////			break
////		}
////
////		destVal = append(destVal, value)
////		oks = true
////
////	}
////
////	if len(errs) > 0 {
////		return false, errors3.NewInvalidValue(errs)
////	}
////
////	if oks {
////		*dest = destVal
////	}
////
////	return true, nil
////
////}
////
////func (this *slice[Field]) SetToBinder(b Binder, v container.KeyValueGetter, suffix ...any) (err error) {
////
////	bind := b.(*slice[Field])
////	_, err = this.SetTo(bind.field, v, suffix...)
////	return err
////
////}

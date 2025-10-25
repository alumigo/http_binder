package binder

//
//type BindSlice[Field, Container any] struct {
//	conversion.Conversions[Field]
//	Fn            func(*Container) *[]Field
//	BinderSources Binder[Field]
//	Binder        BinderSource
//}
//
//func NewBindSlice[Field, Container any](
//	bind func(*Container) *[]Field,
//	options Binder[Field],
//	binder BinderSource,
//) *BindSlice[Field, Container] {
//
//	fn := &BindSlice[Field, Container]{
//		Fn:            bind,
//		BinderSources: options,
//		Binder:        binder,
//	}
//	//fn.SetOption(options...)
//
//	return fn
//}
//
//func (this *BindSlice[Field, Container]) SetOption(options ...Opt) {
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
//func (this *BindSlice[Field, Container]) AppendConvertibles(conversions []conversion.Convertible) {
//
//	this.Conversions = this.Conversions.AppendConvertibles(conversions)
//}
//
//func (this *BindSlice[Field, Container]) IsReceiving(Type source.Source) bool {
//
//	return true
//
//}
//
//func (this *BindSlice[Field, Container]) ForType(Type source.Source) (Binder[Container], bool) {
//
//	//return this, true
//	result, ok := this.BinderSources.ForType(Type)
//	if !ok {
//		return nil, false
//	}
//
//	return &BindSlice[Field, Container]{
//		BinderSources: result,
//		Binder:        this.Binder,
//		Conversions:   arrutil.CloneSlice(this.Conversions),
//		Fn:            this.Fn,
//	}, true
//}
//
//// TODO DUPLCATE CODE FROM Bind ALL
//func (this *BindSlice[Field, Container]) Set(c *Container, v container.KeyValueGetter) (bool, error) {
//
//	values := make([]Field, 0, 8)
//
//	current := this.Fn(c)
//	var length int
//	if current != nil {
//		length = len(*current)
//	} else {
//		current = lo.ToPtr(make([]Field, 0, 8))
//	}
//
//	for i := 0; true; i++ {
//
//		var val Field
//		if i < length {
//			val = (*current)[i]
//		}
//
//		result, err := this.Binder.Get(v, strconv.Itoa(i))
//		if err != nil {
//			panic(err)
//		}
//		//if !result.Valid() {
//		//
//		//	err, _ := result.(error)
//		//
//		//	if err != nil {
//		//		// TODo BUFFER ERROR
//		//		return false, err
//		//	}
//		//
//		//	break
//		//}
//
//		{
//			//rawValue := result.Get()
//			//
//			//val, ok, err := this.conversions.Convert(rawValue)
//			//
//			//if err != nil {
//			//	return false, err
//			//}
//			//
//			//if !ok {
//			//	return false, errors2.NewTypeFromValue(*new(Field), rawValue, nil)
//			//}
//			//values = append(values, val)
//
//			assertResult, ok := result.(container.KeyValueGetter)
//			if ok {
//				var err error
//				ok, err = this.BinderSources.Set(&val, assertResult)
//				if err != nil {
//					// TODo BUFFER ERROR
//					return false, err
//				}
//				if !ok {
//					continue
//				}
//
//			}
//
//			values = append(values, val)
//		}
//
//	}
//
//	*current = values
//
//	//this.BinderSources.Set(container, values)
//	return true, nil
//}

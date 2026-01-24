package bind2

import (
	"reflect"

	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
)

type FieldReflect struct {
	nodeField

	ComposeBind
}

func NewFieldReflect(field node.Field /*, tags []Option*/) (*FieldReflect, bool, error) {

	bind, ok, err := Auto(field.Element() /*, tags*/)
	if !ok || err != nil {
		return nil, ok, err
	}

	result := &FieldReflect{
		nodeField:   field,
		ComposeBind: bind,
	}

	//parsed, err := structtag.Parse(string(field.Field().Tag))
	//if err != nil {
	//	return nil, ok, err
	//}

	//result.tags = arrutil.Map(parsed.Tags(), func(input *structtag.Tag) (target lo.Entry[string, []string], find bool) {
	//
	//	ok = arrutil.In(input.Key, tags)
	//	if !ok {
	//		return
	//	}
	//
	//	return lo.Entry[string, []string]{
	//		Key:   input.Name,
	//		Value: input.Options,
	//	}, true
	//
	//})

	//result.tagsMap = make(map[string]struct{}, len(result.tags))
	//for _, tag := range result.tags {
	//	result.tagsMap[tag.Value] = struct{}{}
	//}

	return result, true, nil
}

//func (this *FieldReflect) Create() any {
//
//	return this.nodeField.Create()
//}
//
//func (this *FieldReflect) Field() reflect.StructField {
//
//	return this.nodeField.Field()
//}
//
//func (this *FieldReflect) Type() reflect.Type {
//
//	return this.nodeField.Type()
//}

//func (this *FieldReflect) AddTags(tags []string) {
//
//}

//func (this *FieldReflect) SetIterator(rv *reflect.Value, value container.Getter) (ok bool, err error) {
//
//	var result container.Getter
//	for _, tag := range this.tags {
//		result, ok, err = container.GetPathsss(value, tag.Key)
//		if !ok || err != nil {
//			return
//		}
//	}
//
//	aa := this.FieldReflect.StructField(lo.ToPtr(rv.Elem())).Addr().Interface()
//	rvs := lo.ToPtr(reflect.ValueOf(aa))
//	return this.ComposeBind.SetIterator(rvs, result)
//
//	//this.FieldReflect.StructField(rv).Set(reflect.ValueOf(result.Get()))
//	//return true, err
//}

//func (this *FieldReflect) Tags() (result []string) {
//
//	for _, tag := range this.tags {
//		if len(tag.Key) > 0 {
//			result = append(result, tag.Key)
//		}
//	}
//	return
//}

func (this *FieldReflect) SetReflect(dest reflect.Value, value container.Getter) (ok bool, err error) {

	ptr := this.nodeField.StructField(dest.Elem()).Addr().Interface()
	//*ptr.(*json.Unmarshaler) = &time.Time{}
	return this.ComposeBind.Set(ptr, value)
}

//func (this *FieldReflect) Set(rv any, value container.Getter) (ok bool, err error) {
//
//	var result container.Getter
//	for _, tag := range this.tags {
//		result, ok, err = container.GetPathsss(value, tag.Key)
//		if !ok || err != nil {
//			return
//		}
//	}
//
//	rvv := reflect.ValueOf(rv).Elem()
//	ptr := this.Field.StructField(rvv).Addr().Interface()
//
//	return this.ComposeBind.Set(ptr, result)
//
//	//this.FieldReflect.StructField(rv).Set(reflect.ValueOf(result.Get()))
//	//return true, err
//}

func (this *FieldReflect) Set(dest any, value container.Getter) (ok bool, err error) {

	return this.SetReflect(reflect.ValueOf(dest), value)

}
func (this *FieldReflect) PreExecute(dest any) (err error) {

	return this.ComposeBind.PreExecute(reflect.ValueOf(dest))

}

func (this *FieldReflect) PostExecute(dest any) (err error) {

	return this.ComposeBind.PostExecute(reflect.ValueOf(dest))

}

//func (this *FieldReflect) SetIterator(rv reflect.Value, value container.Getter) (ok bool, err error) {
//
//	var result container.Getter
//	for _, tag := range this.tags {
//		result, ok, err = container.GetPathsss(value, tag.Key)
//		if !ok || err != nil {
//			return
//		}
//	}
//
//	//rvv := reflect.ValueOf(rv).Elem()
//	ptr := this.Field.StructField(rv).Addr().Interface()
//
//	return this.ComposeBind.Set(ptr, result)
//
//	//this.FieldReflect.StructField(rv).Set(reflect.ValueOf(result.Get()))
//	//return true, err
//}

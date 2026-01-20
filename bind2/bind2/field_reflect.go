package bind2

import (
	"reflect"

	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"github.com/fatih/structtag"
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
)

type FieldReflect struct {
	node.Field
	tags    []lo.Entry[string, []string]
	tagsMap map[string]struct{}
	Bind
}

func NewFieldReflect(field node.Field, tags []string) (*FieldReflect, bool, error) {

	bind, ok, err := Auto(field.Element(), tags)
	if !ok || err != nil {
		return nil, ok, err
	}

	result := &FieldReflect{
		Field: field,
		Bind:  bind,
	}

	parsed, err := structtag.Parse(string(field.Field().Tag))
	if err != nil {
		return nil, ok, err
	}

	result.tags = arrutil.Map(parsed.Tags(), func(input *structtag.Tag) (target lo.Entry[string, []string], find bool) {

		ok = arrutil.In(input.Key, tags)
		if !ok {
			return
		}

		return lo.Entry[string, []string]{
			Key:   input.Name,
			Value: input.Options,
		}, true

	})

	result.tagsMap = make(map[string]struct{}, len(result.tags))
	for _, tag := range result.tags {
		result.tagsMap[tag.Key] = struct{}{}
	}

	return result, true, nil
}

//func (this *FieldReflect) SetReflect(rv *reflect.Value, value container.Getter) (ok bool, err error) {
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
//	return this.Bind.SetReflect(rvs, result)
//
//	//this.FieldReflect.StructField(rv).Set(reflect.ValueOf(result.Get()))
//	//return true, err
//}

func (this *FieldReflect) SetReflect(rv reflect.Value, value container.Getter) (ok bool, err error) {

	result := value
	ok = true
	for _, tag := range this.tags {
		result, ok, err = container.GetPathsss(value, tag.Key)
		if !ok || err != nil {
			return
		}
	}

	ptrElement := rv.Elem()
	ptr := this.Field.StructField(ptrElement).Addr().Interface()

	ok, err = this.Bind.Set(ptr, result)
	return ok, err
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
//	return this.Bind.Set(ptr, result)
//
//	//this.FieldReflect.StructField(rv).Set(reflect.ValueOf(result.Get()))
//	//return true, err
//}

func (this *FieldReflect) Set(rv any, value container.Getter) (ok bool, err error) {

	return this.SetReflect(reflect.ValueOf(rv), value)

}

//func (this *FieldReflect) SetReflect(rv reflect.Value, value container.Getter) (ok bool, err error) {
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
//	return this.Bind.Set(ptr, result)
//
//	//this.FieldReflect.StructField(rv).Set(reflect.ValueOf(result.Get()))
//	//return true, err
//}

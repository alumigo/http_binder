package bind2

//
//import (
//	"reflect"
//
//	"github.com/aeralia/reflection/node"
//	"github.com/aeralia/value/container"
//	"github.com/fatih/structtag"
//	"github.com/gookit/goutil/arrutil"
//	"github.com/samber/lo"
//)
//
//type Field[T any] struct {
//	node.Field
//	tags []lo.Entry[string, []string]
//	Bind
//}
//
//func NewFieldT[T any](field node.Field, tags []string) (*Field[T], bool, error) {
//
//	bind, ok, err := Auto(field.Element(), tags)
//	if !ok || err != nil {
//		return nil, ok, err
//	}
//
//	result := &Field[T]{
//		Field: field,
//		Bind:  bind,
//	}
//
//	parsed, err := structtag.Parse(string(field.Field().Tag))
//	if err != nil {
//		return nil, ok, err
//	}
//
//	result.tags = arrutil.Map(parsed.Tags(), func(input *structtag.Tag) (target lo.Entry[string, []string], find bool) {
//
//		ok = arrutil.In(input.Key, tags)
//		if !ok {
//			return
//		}
//
//		return lo.Entry[string, []string]{
//			Key:   input.Name,
//			Value: input.Options,
//		}, true
//
//	})
//
//	return result, true, nil
//}
//
//func (this *Field[T]) SetReflect(rv reflect.Value, value container.Getter) (ok bool, err error) {
//
//	var result container.Getter
//	for _, tag := range this.tags {
//		result, ok, err = container.GetPathsss(value, tag.Key)
//		if !ok || err != nil {
//			return
//		}
//	}
//
//	ptrElement := rv.Elem()
//
//	return this.Bind.Set(
//		this.Field.StructField(ptrElement).Addr().Interface(),
//		result,
//	)
//
//}
//
//func (this *Field[T]) Set(rv any, value container.Getter) (ok bool, err error) {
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
//	//this.Field.StructFieldT(rv).Set(reflect.ValueOf(result.Get()))
//	//return true, err
//}
//
//func (this *Field[T]) SetT(rv *T, value container.Getter) (ok bool, err error) {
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
//	//this.Field.StructFieldT(rv).Set(reflect.ValueOf(result.Get()))
//	//return true, err
//}

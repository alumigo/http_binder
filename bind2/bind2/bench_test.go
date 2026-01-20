package bind2

import (
	"encoding/json"
	"reflect"
	"runtime"
	"testing"
	"time"

	conversion_type "github.com/aeralia/conversion/type"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
)

func init() {

	RegisterFactory(NewStruct[Struct[StructTest]])
}

func BenchmarkBind(b *testing.B) {

	N, _ := node.NewStruct(reflect.TypeOf(StructTest{}))
	str, _, _ := NewStructReflect(N, []string{"json"})
	str.AddConversionsNested(conversion_type.Json())

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &StructTest{}
		src, _ := container.NewJson(testBasic)
		_, _ = str.Set(instance, src)
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

func BenchmarkBindStaticJson(b *testing.B) {

	f := factories
	_ = f
	N, _ := node.NewStruct(reflect.TypeOf(StructTest{}))
	str1, _, _ := NewStruct[StructTest](N, []string{"json"})
	str := str1.(*Struct[StructTest])
	str.AddConversionsNested(conversion_type.Json())
	src, _ := container.NewJson(testBasic)

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &StructTest{}
		_, _ = str.Set(instance, src)
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

func BenchmarkNative(b *testing.B) {

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &StructTest{}
		_ = json.Unmarshal(testBasic, instance)

	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

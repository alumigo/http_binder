package binder

import (
	"encoding/json"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
)

var (
	benchmarkBinder Bind
	once            sync.Once
)

func BindFactoryBenchmark() Bind {
	once.Do(func() {
		N, ok := node.NewStruct(reflect.TypeOf(StructRegisteredTest{}))
		if !ok {
			panic("failed to construct StructRegisteredTest")
		}

		str, ok, err := Auto(N)
		if err != nil {
			panic(err)
		}
		if !ok {
			panic("failed to construct StructRegisteredTest")
		}

		err = str.OptionRecursive(OptTagKey([]string{"json"}))
		if err != nil {
			panic(err)
		}

		_ = str.OptionRecursive(func(n node.Node) error {
			bind, ok := n.(Bind)
			if ok {
				bind.AddConversions(conversion.Json())
			}
			return nil
		})

		benchmarkBinder = str
	})
	return benchmarkBinder
}

func BenchmarkBind(b *testing.B) {

	benchStr := BindFactoryBenchmark()

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &StructRegisteredTest{}
		src, _ := container.NewJson(testBasic)
		_, _ = benchStr.Set(instance, src)
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

func BenchmarkBindStaticJson(b *testing.B) {

	benchStr := BindFactoryBenchmark()
	src, _ := container.NewJson(testBasic)

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &StructRegisteredTest{}
		_, _ = benchStr.Set(instance, src)
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

func BenchmarkNative(b *testing.B) {

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		instance := &StructRegisteredTest{}
		_ = json.Unmarshal(testBasic, instance)

	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

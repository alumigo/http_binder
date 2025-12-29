package test

import (
	"runtime"
	"testing"
	"time"
)

func BenchmarkTestFn(b *testing.B) {

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		a := NewA([]string{"a", "b", "c", "e", "f", "g", "h", "i"})
		_ = a

	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

func BenchmarkTestDef(b *testing.B) {

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		a := func(a []string) *A {
			return NewA([]string{"a", "b", "c", "e", "f", "g", "h", "i"})
		}
		_ = a
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")

}

func BenchmarkTestDefCapture(b *testing.B) {

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		capture := []string{"a", "b", "c", "e", "f", "g", "h", "i"}

		a := func(a []string) *A {
			return NewA(capture)
		}
		_ = a
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")

}

type A struct {
	val []string
}

func NewA(val []string) *A {
	return &A{val: val}
}

//func TestTestDef(t *testing.T) {
//
//}

//func ArrayAssert[T any](conversions []conversion.GetConversion[T]) []conversion.Convertible {
//
//	return []conversion.Convertible(conversions)
//}

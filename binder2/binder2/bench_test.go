package binder2

import (
	"encoding/json"
	"runtime"
	"testing"
	"time"

	conversion_type "github.com/aeralia/conversion/type"
	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/value/container"
)

type BenchTest struct {
	String string `json:"string"`
	BenchTestAnonymous
	*BenchTestAnonymousPtr
	Int    int            `json:"int"`
	Bool   bool           `json:"bool"`
	Uint64 *uint64        `json:"uint64"`
	Slice  []string       `json:"slice"`
	Map    map[string]int `json:"map"`
	Sub    TestBasicSub   `json:"sub"`
}

func (this *BenchTest) Schema() Schema[BenchTest] {

	this.BenchTestAnonymousPtr = &BenchTestAnonymousPtr{}

	r := NewStruct(this, []Addressable{

		Field(&this.Int, NewPrimitive[int](),
			key.New("int"),
		),

		Field(&this.AnonString, NewPrimitive[string](),
			key.New("anonString"),
		),

		Field(&this.AnonBoolean, NewPrimitive[bool](),
			key.New("anonBoolean"),
		),

		Field(&this.AnonStringPtr, NewPrimitive[string](),
			key.New("anonStringPtr"),
		),

		Field(&this.AnonBooleanPtr, NewPrimitive[bool](),
			key.New("anonBooleanPtr"),
		),

		Field(&this.String, NewPrimitive[string](),
			key.New("string"),
		),

		Field(&this.Bool, NewPrimitive[bool](),
			key.New("bool"),
		),

		Field(&this.Uint64, Pointer[uint64](NewPrimitive[uint64]()),
			key.New("uint64"),
		),

		Field(&this.Slice, Slice[string](NewPrimitive[string]()),
			key.New("slice"),
		),

		Field(&this.Map, Map[string, int](NewPrimitive[int]()),
			key.New("map"),
		),

		Field(&this.Sub, this.Sub.Schema(),
			key.New("sub"),
		),
	}, ConvertiblesRecursive[BenchTest](conversion_type.Json()...))

	return r
}

type BenchTestAnonymous struct {
	AnonString  string `json:"anonString,omitempty"`
	AnonBoolean bool   `json:"anonBoolean,omitempty"`
}

func (this *BenchTestAnonymous) Schema() Schema[BenchTestAnonymous] {

	r := NewStruct(this, []Addressable{

		Field(&this.AnonString, NewPrimitive[string](),
			key.New("anonString"),
		),

		Field(&this.AnonBoolean, NewPrimitive[bool](),
			key.New("anonBoolean"),
		),
	}, ConvertiblesRecursive[BenchTestAnonymous](conversion_type.Json()...))

	return r
}

type BenchTestAnonymousPtr struct {
	AnonStringPtr  string `json:"anonStringPtr,omitempty"`
	AnonBooleanPtr bool   `json:"anonBooleanPtr,omitempty"`
}

func (this *BenchTestAnonymousPtr) Schema() Schema[BenchTestAnonymousPtr] {

	r := NewStruct(this, []Addressable{

		Field(&this.AnonStringPtr, NewPrimitive[string](),
			key.New("anonString"),
		),

		Field(&this.AnonBooleanPtr, NewPrimitive[bool](),
			key.New("anonBoolean"),
		),
	}, ConvertiblesRecursive[BenchTestAnonymousPtr](conversion_type.Json()...))

	return r
}

func BenchmarkBind(b *testing.B) {

	instance := &BenchTest{}
	schema := (&BenchTest{}).Schema()
	src, _ := container.NewJson(testBasic)

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		ok, err := schema.Set(instance, src, nil)
		_ = ok
		_ = err
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

func BenchmarkNative(b *testing.B) {

	instance := &BenchTest{}

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		err := json.Unmarshal(testBasic, instance)
		_ = err
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

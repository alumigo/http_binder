package binder

import (
	"encoding/json"
	"runtime"
	"testing"
	"time"

	conversion_type "github.com/aeralia/conversion/type"
	"github.com/aeralia/http_binder/key"
	"github.com/aeralia/value/container"
)

var testBenchBasic = func() []byte {

	result, err := json.Marshal(map[string]any{
		"string":         "str",
		"int":            1,
		"bool":           true,
		"uint64":         10,
		"anonString":     "anonString",
		"anonBoolean":    true,
		"anonStringPtr":  "anonString",
		"anonBooleanPtr": true,
		"slice": []any{
			"str1",
			"str2",
			"str3",
			"str4",
			"str5",
			"str6",
			"str7",
			"str8",
			"str9",
			"str10",
		},
		"map": map[string]any{
			"A": 1,
			"B": 2,
			"C": 3,
			"D": 4,
			"E": 5,
			"F": 6,
			"G": 7,
			"H": 8,
			"I": 9,
			"J": 10,
		},
		"sub": map[string]any{
			"string": "str11",
			"int":    11,
		},
	})

	if err != nil {
		panic(err)
	}

	return result
}()

type BenchTest struct {
	String string `json:"string"`
	BenchTestAnonymous
	*BenchTestAnonymousPtr
	Int    int                `json:"int"`
	Bool   bool               `json:"bool"`
	Uint64 *uint64            `json:"uint64"`
	Slice  []string           `json:"slice"`
	Map    map[string]int     `json:"map"`
	Sub    TestStructBasicSub `json:"sub"`
}

func (this *BenchTest) Binder() BinderT[BenchTest] {

	this.BenchTestAnonymousPtr = &BenchTestAnonymousPtr{}

	r := NewStructX(this, []Addressable{

		NewField(&this.Int, NewPrimitive[int](
			OptKey[int]("int"),
			//OptParameter[int](key.New("int"))
		)),

		NewField(&this.AnonString, NewPrimitive[string](
			OptParameter[string](key.New("anonString"))),
		),

		NewField(&this.AnonBoolean, NewPrimitive[bool](
			OptParameter[bool](key.New("anonBoolean")),
		)),

		NewField(&this.AnonStringPtr, NewPrimitive[string](
			OptParameter[string](key.New("anonStringPtr")),
		)),

		NewField(&this.AnonBooleanPtr, NewPrimitive[bool](
			OptParameter[bool](key.New("anonBooleanPtr"))),
		),

		NewField(&this.String, NewPrimitive[string](
			OptParameter[string](key.New("string"))),
		),

		NewField(&this.Bool, NewPrimitive[bool](
			OptParameter[bool](key.New("bool"))),
		),

		NewField(&this.Uint64, Pointer[uint64](NewPrimitive[uint64](
			OptParameter[uint64](key.New("uint64")))),
		),

		NewField(&this.Slice, NewSlice[string](NewPrimitive[string](),
			OptParameter[[]string](key.New("slice"))),
		),

		NewField(&this.Map, NewMapPrimitive[string, int](
			OptParameter[map[string]int](key.New("map"))),
		),

		NewField(&this.Sub, this.Sub.Binder(
			OptParameter[TestStructBasicSub](key.New("sub")),
		)),
	}, OptConvertiblesRecursive[BenchTest](conversion_type.Json()...))

	return r
}

type BenchTestAnonymous struct {
	AnonString  string `json:"anonString,omitempty"`
	AnonBoolean bool   `json:"anonBoolean,omitempty"`
}

func (this *BenchTestAnonymous) Binder() BinderT[BenchTestAnonymous] {

	return NewStructX(this, []Addressable{

		NewField(&this.AnonString, NewPrimitive[string](
			OptParameter[string](key.New("anonString")),
		)),

		NewField(&this.AnonBoolean, NewPrimitive[bool](
			OptParameter[bool](key.New("anonBoolean")),
		)),
	}, OptConvertiblesRecursive[BenchTestAnonymous](conversion_type.Json()...))

}

type BenchTestAnonymousPtr struct {
	AnonStringPtr  string `json:"anonStringPtr,omitempty"`
	AnonBooleanPtr bool   `json:"anonBooleanPtr,omitempty"`
}

func (this *BenchTestAnonymousPtr) Binder() BinderT[BenchTestAnonymousPtr] {

	return NewStructX(this, []Addressable{

		NewField(&this.AnonStringPtr, NewPrimitive[string](
			OptParameter[string](key.New("anonString")),
		)),

		NewField(&this.AnonBooleanPtr, NewPrimitive[bool](
			OptParameter[bool](key.New("anonString")),
		)),
	}, OptConvertiblesRecursive[BenchTestAnonymousPtr](conversion_type.Json()...))

}

func BenchmarkBind(b *testing.B) {

	instance := &BenchTest{}
	binder := (&BenchTest{}).Binder()
	src, _ := container.NewJson(testBenchBasic)

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		_, _ = binder.Set(instance, src)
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

		_ = json.Unmarshal(testBenchBasic, instance)

	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}

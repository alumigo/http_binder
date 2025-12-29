package binder2

//
//import (
//	"encoding/json"
//	"testing"
//
//	conversion_type "github.com/aeralia/conversion/type"
//	errors2 "github.com/aeralia/errors/errors"
//	"github.com/aeralia/errors/errorss"
//	"github.com/aeralia/http_binder/binder2/key"
//	"github.com/aeralia/value/container"
//	"github.com/stretchr/testify/assert"
//)
//
//var testBasic = func() []byte {
//
//	result, err := json.Marshal(map[string]any{
//		"string":         "str",
//		"int":            1,
//		"bool":           true,
//		"uint64":         10,
//		"anonString":     "anonString",
//		"anonBoolean":    true,
//		"anonStringPtr":  "anonString",
//		"anonBooleanPtr": true,
//		"slice":          []any{"str1", "str2"},
//		"map": map[string]any{
//			"A": 1,
//			"B": 2,
//		},
//		"sub": map[string]any{
//			"string": "str11",
//			"int":    11,
//		},
//	})
//
//	if err != nil {
//		panic(err)
//	}
//
//	return result
//}()
//
//type TestNested struct {
//	String string `json:"string"`
//	TestNestedAnonymous
//	TestAnonymousTagged `json:"testAnonymousTagged"`
//	*BenchTestAnonymousPtr
//	Int    int            `json:"int"`
//	Bool   bool           `json:"bool"`
//	Uint64 *uint64        `json:"uint64"`
//	Slice  []string       `json:"slice"`
//	Map    map[string]int `json:"map"`
//	Sub    TestBasicSub        `json:"sub"`
//	TestNestedAnonymousNested
//}
//
//func (this *TestNested) Schema() Schema[TestNested] {
//
//	this.BenchTestAnonymousPtr = &BenchTestAnonymousPtr{}
//
//	r := NewStruct(this, []Addressable{
//
//		Field(&this.Int, NewPrimitive[int](),
//			key.New("int"),
//		),
//
//		Field(&this.AnonString, NewPrimitive[string](),
//			key.New("anonString"),
//		),
//
//		Field(&this.AnonBoolean, NewPrimitive[bool](),
//			key.New("anonBoolean"),
//		),
//
//		Field(&this.AnonStringPtr, NewPrimitive[string](),
//			key.New("anonStringPtr"),
//		),
//
//		Field(&this.AnonBooleanPtr, NewPrimitive[bool](),
//			key.New("anonBooleanPtr"),
//		),
//
//		Field(&this.String, NewPrimitive[string](),
//			key.New("string"),
//		),
//
//		Field(&this.Bool, NewPrimitive[bool](),
//			key.New("bool"),
//		),
//
//		Field(&this.Uint64, Pointer[uint64](NewPrimitive[uint64]()),
//			key.New("uint64"),
//		),
//
//		Field(&this.Slice, Slice[string](NewPrimitive[string]()),
//			key.New("slice"),
//		),
//
//		Field(&this.Map, Map[string, int](NewPrimitive[int]()),
//			key.New("map"),
//		),
//
//		Field(&this.Sub, this.Sub.Schema(),
//			key.New("sub"),
//		),
//	}, ConvertiblesRecursive[TestNested](conversion_type.Json()...))
//
//	return r
//}
//
//type TestNestedAnonymous struct {
//	AnonString  string `json:"anonString,omitempty"`
//	AnonBoolean bool   `json:"anonBoolean,omitempty"`
//}
//
//func (this *TestNestedAnonymous) Schema() Schema[TestNestedAnonymous] {
//
//	r := NewStruct(this, []Addressable{
//
//		Field(&this.AnonString, NewPrimitive[string](),
//			key.New("anonString"),
//		),
//
//		Field(&this.AnonBoolean, NewPrimitive[bool](),
//			key.New("anonBoolean"),
//		),
//	}, ConvertiblesRecursive[TestNestedAnonymous](conversion_type.Json()...))
//
//	return r
//}
//
//type TestNestedAnonymousNested struct {
//	AnonStringNested     string                 `json:"anonString,omitempty"`
//	AnonBooleanNested    bool                   `json:"anonBoolean,omitempty"`
//	AnonBooleanNestedSub TestAnonymousNestedSub `json:"testAnonymousNestedSub,omitempty"`
//}
//
//func (this *TestNestedAnonymousNested) Schema() Schema[TestNestedAnonymousNested] {
//
//	r := NewStruct(this, []Addressable{
//
//		Field(&this.AnonStringNested, NewPrimitive[string](),
//			key.New("anonString"),
//		),
//
//		Field(&this.AnonBooleanNested, NewPrimitive[bool](),
//			key.New("anonBoolean"),
//		),
//	}, ConvertiblesRecursive[TestNestedAnonymousNested](conversion_type.Json()...))
//
//	return r
//}
//
//type TestAnonymousNestedSub struct {
//	AnonStringNestedSub  string `json:"anonStringNestedSub,omitempty"`
//	AnonBooleanNestedSub bool   `json:"anonBooleanNestedSub,omitempty"`
//}
//
//func (this *TestAnonymousNestedSub) Schema() Schema[TestAnonymousNestedSub] {
//
//	r := NewStruct(this, []Addressable{
//
//		Field(&this.AnonStringNestedSub, NewPrimitive[string](),
//			key.New("anonString"),
//		),
//
//		Field(&this.AnonBooleanNestedSub, NewPrimitive[bool](),
//			key.New("anonBoolean"),
//		),
//	}, ConvertiblesRecursive[TestAnonymousNestedSub](conversion_type.Json()...))
//
//	return r
//}
//
//type TestAnonymousTagged struct {
//	AnonStringTagged  string `json:"anonStringTagged,omitempty"`
//	AnonBooleanTagged bool   `json:"anonBooleanTagged,omitempty"`
//}
//
//func (this *TestAnonymousTagged) Schema() Schema[TestAnonymousTagged] {
//
//	r := NewStruct(this, []Addressable{
//
//		Field(&this.AnonStringTagged, NewPrimitive[string](),
//			key.New("anonString"),
//		),
//
//		Field(&this.AnonBooleanTagged, NewPrimitive[bool](),
//			key.New("anonBoolean"),
//		),
//	}, ConvertiblesRecursive[TestAnonymousTagged](conversion_type.Json()...))
//
//	return r
//}
//
//type BenchTestAnonymousPtr struct {
//	AnonStringPtr  string `json:"anonStringPtr,omitempty"`
//	AnonBooleanPtr bool   `json:"anonBooleanPtr,omitempty"`
//}
//
//func (this *BenchTestAnonymousPtr) Schema() Schema[BenchTestAnonymousPtr] {
//
//	r := NewStruct(this, []Addressable{
//
//		Field(&this.AnonStringPtr, NewPrimitive[string](),
//			key.New("anonString"),
//		),
//
//		Field(&this.AnonBooleanPtr, NewPrimitive[bool](),
//			key.New("anonBoolean"),
//		),
//	}, ConvertiblesRecursive[BenchTestAnonymousPtr](conversion_type.Json()...))
//
//	return r
//}
//
//type TestBasicSub struct {
//	String string `json:"string"`
//	Int    int    `json:"int"`
//}
//
//func (this *TestBasicSub) Schema() Schema[TestBasicSub] {
//
//	r := NewStruct(this, []Addressable{
//
//		Field(&this.Int, NewPrimitive[int](),
//			key.New("int"),
//		),
//
//		Field(&this.String, NewPrimitive[string](),
//			key.New("string"),
//		),
//	})
//
//	return r
//}
//
//func TestTest(t *testing.T) {
//
//	bind := &TestNested{}
//	schema := (&TestNested{}).Schema()
//
//	source, err := container.NewJson(testBasic)
//	assert.NoError(t, err)
//
//	ok, err := schema.Set(bind, source, nil)
//	assert.NoError(t, err)
//	assert.True(t, ok)
//
//	marshal := &TestNested{}
//	err = json.Unmarshal(testBasic, marshal)
//	assert.NoError(t, err)
//
//	assert.Equal(t, bind, marshal)
//
//}
//
//type TestBasicStruct struct {
//	String string         `json:"string"`
//	Int    int            `json:"int"`
//	Bool   bool           `json:"bool"`
//	Slice  []string       `json:"slice"`
//	Map    map[string]int `json:"map"`
//	Sub    TestBasicSub        `json:"sub"`
//}
//
//func (this *TestBasicStruct) Schema() Schema[TestBasicStruct] {
//
//	r := NewStruct(this, []Addressable{
//
//		Field(&this.Int, NewPrimitive[int](),
//			key.New("int"),
//		),
//
//		Field(&this.String, NewPrimitive[string](),
//			key.New("string"),
//		),
//
//		Field(&this.Bool, NewPrimitive[bool](),
//			key.New("bool"),
//		),
//
//		Field(&this.Slice, Slice[string](NewPrimitive[string]()),
//			key.New("slice"),
//		),
//
//		Field(&this.Map, Map[string, int](NewPrimitive[int]()),
//			key.New("map"),
//		),
//
//		Field(&this.Sub, this.Sub.Schema(),
//			key.New("sub"),
//		),
//	}, ConvertiblesRecursive[TestBasicStruct](conversion_type.Json()...))
//
//	return r
//}
//
//func TestBasic(t *testing.T) {
//	t.Parallel()
//
//	testCases := []struct {
//		name        string
//		setter      func() Setter
//		error       error
//		param       any
//		paramTarget func() any
//	}{
//		{
//			name: "success",
//			setter: func() Setter {
//
//				basic := &TestBasicStruct{}
//				return basic.Schema()
//			},
//			paramTarget: func() any {
//
//				return &TestBasicStruct{}
//			},
//			param: map[string]any{
//				"string":         "str",
//				"int":            1,
//				"bool":           true,
//				"anonString":     "anonString",
//				"anonBoolean":    true,
//				"anonStringPtr":  "anonString",
//				"anonBooleanPtr": true,
//				"slice":          []any{"str1", "str2"},
//				"map": map[string]any{
//					"A": 1,
//					"B": 2,
//				},
//				"sub": map[string]any{
//					"string": "str11",
//					"int":    11,
//				},
//			},
//		},
//		{
//			name: "error",
//			setter: func() Setter {
//
//				basic := &TestBasicStruct{}
//				return basic.Schema()
//			},
//			paramTarget: func() any {
//
//				return &TestBasicStruct{}
//			},
//			param: map[string]any{
//				"string":         "str",
//				"int":            "1",
//				"bool":           true,
//				"anonString":     "anonString",
//				"anonBoolean":    true,
//				"anonStringPtr":  "anonString",
//				"anonBooleanPtr": true,
//				"slice":          []any{"str1", 1},
//				"map": map[string]any{
//					"A": 1,
//					"B": 2,
//				},
//			},
//			error: errorss.NewErrors([]error{
//				errors2.NewWithKey([]any{"int"}, errors2.NewTypeFromValue(0, "", nil)),
//				errors2.NewWithKey([]any{"slice", 1}, errors2.NewTypeFromValue("", float64(0), nil)),
//			}),
//		},
//	}
//
//	for _, testCase := range testCases {
//
//		t.Run(testCase.name, func(t *testing.T) {
//
//			t.Parallel()
//
//			schema := testCase.setter()
//			Json, err := json.Marshal(testCase.param)
//			assert.NoError(t, err)
//
//			Container, err := container.NewJson(Json)
//			assert.NoError(t, err)
//
//			jsonStruct := testCase.paramTarget()
//			_ = json.Unmarshal(Json, jsonStruct)
//			//assert.NoError(t, err)
//
//			binderStruct := testCase.paramTarget()
//			ok, err := schema.Set(binderStruct, Container, nil)
//
//			if testCase.error != nil {
//
//				assert.Equal(t, testCase.error, err)
//
//			} else {
//
//				assert.True(t, ok)
//				assert.NoError(t, err)
//
//				assert.Equal(t, binderStruct, jsonStruct)
//			}
//
//		})
//	}
//}

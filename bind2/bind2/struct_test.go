package bind2

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

var testBasic = func() []byte {

	result, err := json.Marshal(map[string]any{
		"string":         "str",
		"int":            1,
		"bool":           true,
		"uint64":         10,
		"anonString":     "anonString",
		"anonInt":        11,
		"anonBoolean":    true,
		"anonStringPtr":  "anonStringPtr",
		"anonIntPtr":     12,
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
		"ptrSubReg": map[string]any{
			"string": "ptrSubReg",
			"int":    1001,
			"bool":   true,
		},
		"ptrSub": map[string]any{
			"string": "ptrSub",
			"int":    1002,
			"bool":   true,
		},
		"sub": map[string]any{
			"string": "sub",
			"int":    1003,
			"bool":   true,
		},
		"subReg": map[string]any{
			"string": "subReg",
			"int":    1004,
			"bool":   true,
		},
		"subs": []map[string]any{
			{
				"string": "subs 1",
				"int":    10,
				"bool":   true,
			},
			{
				"string": "subs 2",
				"int":    20,
				"bool":   true,
			},
		},
		"subMaps": map[string]map[string]any{
			"subMap1": {
				"string": "subs map 1",
				"int":    100,
				"bool":   true,
			},
			"subMap2": {
				"string": "subs map 2",
				"int":    200,
				"bool":   true,
			},
		},
		"any": map[string]int{
			"a": 1,
			"b": 2,
			"c": 3,
			"d": 4,
		},
		"time": "2026-01-21T19:13:15+07:00",
	})

	if err != nil {
		panic(err)
	}

	return result
}()

type StructRegisteredTest struct {
	String string `json:"string"`
	StructAnonymouseRegisteredTest
	*StructAnonymousePtrRegisteredTest
	Int       *int                               `json:"int"`
	Uint64    *uint64                            `json:"uint64"`
	Bool      bool                               `json:"bool"`
	Slice     []string                           `json:"slice"`
	Map       map[string]int                     `json:"map"`
	PtrSubReg *StructSubRegisteredTest           `json:"ptrSubReg"`
	PtrSub    *StructSubRegisteredTest           `json:"ptrSub"`
	SubReg    StructSubRegisteredTest            `json:"subReg"`
	Sub       StructSubRegisteredTest            `json:"sub"`
	Subs      []StructSubRegisteredTest          `json:"subs"`
	SubMaps   map[string]StructSubRegisteredTest `json:"subMaps"`
	Any       any                                `json:"any"`
	Time      time.Time                          `json:"time"`
}
type StructSubRegisteredTest struct {
	String string `json:"string"`
	Int    int    `json:"int"`
	Bool   bool   `json:"bool"`
}

type StructAnonymouseRegisteredTest struct {
	AnonString string `json:"anonString"`
	AnonInt    int    `json:"anonInt"`
	AnonBool   bool   `json:"anonBoolean"`
}
type StructAnonymousePtrRegisteredTest struct {
	AnonStringPtr string `json:"anonStringPtr"`
	AnonIntPtr    int    `json:"anonIntPtr"`
	AnonBoolPtr   bool   `json:"anonBooleanPtr"`
}

type StructTest struct {
	String string `json:"string"`
	StructAnonymouseTest
	*StructAnonymousePtrTest
	Int       *int                     `json:"int"`
	Uint64    *uint64                  `json:"uint64"`
	Bool      bool                     `json:"bool"`
	Slice     []string                 `json:"slice"`
	Map       map[string]int           `json:"map"`
	PtrSubReg *StructSubTest           `json:"ptrSubReg"`
	PtrSub    *StructSubTest           `json:"ptrSub"`
	SubReg    StructSubTest            `json:"subReg"`
	Sub       StructSubTest            `json:"sub"`
	Subs      []StructSubTest          `json:"subs"`
	SubMaps   map[string]StructSubTest `json:"subMaps"`
	Any       any                      `json:"any"`
	Time      time.Time                `json:"time"`
}
type StructSubTest struct {
	String string `json:"string"`
	Int    int    `json:"int"`
	Bool   bool   `json:"bool"`
}

type StructAnonymouseTest struct {
	AnonString string `json:"anonString"`
	AnonInt    int    `json:"anonInt"`
	AnonBool   bool   `json:"anonBoolean"`
}
type StructAnonymousePtrTest struct {
	AnonStringPtr string `json:"anonStringPtr"`
	AnonIntPtr    int    `json:"anonIntPtr"`
	AnonBoolPtr   bool   `json:"anonBooleanPtr"`
}

func init() {

	RegisterFactory(NewStruct[time.Time])
	RegisterFactory(NewStruct[StructRegisteredTest])

	RegisterFactory(NewStruct[StructAnonymouseRegisteredTest])
	RegisterFactory(NewPointer[StructAnonymouseRegisteredTest])

	RegisterFactory(NewStruct[StructSubRegisteredTest])
	RegisterFactory(NewPointer[StructSubRegisteredTest])

	RegisterFactory(NewStruct[StructAnonymousePtrRegisteredTest])
	RegisterFactory(NewPointer[StructAnonymousePtrRegisteredTest])

	RegisterFactory(NewMap[string, StructSubTest])
	RegisterFactory(NewStruct[StructSubRegisteredTest])
	RegisterFactory(NewPointer[StructSubRegisteredTest])
	RegisterFactory(NewStruct[StructSubRegisteredTest])
	RegisterFactory(NewPointer[StructSubRegisteredTest])
	RegisterFactory(NewSlice[StructSubRegisteredTest])
	RegisterFactory(NewSlice[StructSubRegisteredTest])
}

//
//func TagKeyTest(tags []string) Option {
//
//	return func(bind Bind, field *lo.Entry[int, Field]) error {
//
//		if field == nil {
//			return nil
//		}
//		parsed, err := structtag.Parse(string(field.Value.Field().Tag))
//		if err != nil {
//			panic(err)
//			return nil
//		}
//
//		result := arrutil.Map(parsed.Tags(), func(input *structtag.Tag) (target string, find bool) {
//
//			ok := arrutil.In(input.Key, tags)
//			if !ok {
//				return
//			}
//
//			return input.Name, true
//		})
//
//		bind.(StructBind).AddKey(field.Key, result)
//
//		return nil
//	}
//}
//
//func SeparateTest(fn func(bind Bind) error) Option {
//
//	return func(bind Bind, l *lo.Entry[int, Field]) error {
//
//		err := fn(bind)
//		if err != nil {
//			panic(err)
//		}
//
//		if l != nil {
//			err = fn(l.Value)
//			if err != nil {
//				panic(err)
//			}
//		}
//
//		return nil
//
//	}
//}

func TestStructVsNativeJson(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bind     Bind
		instance func() any
		source   container.Getter
		isSet    bool
	}{
		{
			name:  "all registered",
			isSet: true,
			instance: func() any {
				return &StructRegisteredTest{}
			},
			bind: func() Bind {

				Node, ok := node.NewStruct(reflect.TypeOf(StructRegisteredTest{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.ApplyOptionsRecursively(OptApplyToBindAndField(func(bind Bind) error {
					bind.AddConversions(conversion.Json())
					return nil
				}))
				assert.NoError(t, err)
				return str

			}(),
			source: func() container.Getter {
				result, err := container.NewJson(testBasic)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "all unregistered",
			isSet: true,
			instance: func() any {
				return &StructTest{}
			},
			bind: func() Bind {

				Node, ok := node.NewStruct(reflect.TypeOf(StructTest{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.ApplyOptionsRecursively(OptApplyToBindAndField(func(bind Bind) error {
					bind.AddConversions(conversion.Json())
					return nil
				}))
				assert.NoError(t, err)

				return str

			}(),
			source: func() container.Getter {
				result, err := container.NewJson(testBasic)
				assert.NoError(t, err)
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			target := testCase.instance()
			N := testCase.bind
			ok, err := N.Set(target, testCase.source)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				instanceJson := testCase.instance()
				err = json.Unmarshal(testBasic, instanceJson)
				assert.NoError(t, err)
				assert.Equal(t, target, instanceJson)
			}

		})
	}

}

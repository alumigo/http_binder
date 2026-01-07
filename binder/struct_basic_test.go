package binder

import (
	"encoding/json"
	"testing"

	conversion_type "github.com/aeralia/conversion/type"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/errors/errorss"
	"github.com/aeralia/http_binder/key"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type TestStructBasicSub struct {
	String string `json:"string"`
	Int    int    `json:"int"`
}

func (this *TestStructBasicSub) Binder(opts ...Option[TestStructBasicSub]) BinderT[TestStructBasicSub] {

	return NewStructX(this, []Addressable{

		NewField(&this.Int, NewPrimitive[int](
			OptParameter[int](key.New("int")),
		)),

		NewField(&this.String, NewPrimitive[string](
			OptParameter[string](key.New("string")),
		)),
	}, opts...)

}

type TestStructBasicStruct struct {
	String string             `json:"string"`
	Int    int                `json:"int"`
	Uint64 *uint64            `json:"uint64"`
	Bool   bool               `json:"bool"`
	Slice  []string           `json:"slice"`
	Map    map[string]int     `json:"map"`
	Sub    TestStructBasicSub `json:"sub"`
}

func (this *TestStructBasicStruct) Binder() BinderT[TestStructBasicStruct] {

	return NewStructX(this, []Addressable{

		NewField(&this.Int, NewPrimitive[int](
			OptDefault[int](50),
			OptParameter[int](key.New("int")),
		)),

		NewField(&this.String, NewPrimitive[string](
			OptDefault[string]("default"),
			OptParameter[string](key.New("string")),
		)),

		NewField(&this.Uint64, Pointer[uint64](NewPrimitive[uint64](
			OptDefault[uint64](60),
			OptParameter[uint64](key.New("uint64")),
		))),

		NewField(&this.Bool, NewPrimitive[bool](
			OptDefault[bool](true),
			OptParameter[bool](key.New("bool")),
		)),

		NewField(&this.Slice, NewSlice[string](NewPrimitive[string](),
			OptDefault[[]string]([]string{
				"default 1",
				"default 2",
			}),
			OptParameter[[]string](key.New("slice")),
		)),

		NewField(&this.Map, NewMap[string, int](NewPrimitive[string](), NewPrimitive[int](),
			OptDefault[map[string]int](map[string]int{
				"default 1": 1,
				"default 2": 2,
			}),
			OptParameter[map[string]int](key.New("map")),
		)),

		NewField(&this.Sub, this.Sub.Binder(
			OptParameter[TestStructBasicSub](key.New("sub")),
			OptDefault[TestStructBasicSub](TestStructBasicSub{
				String: "sub default",
				Int:    90,
			})),
		),
	},
		OptConvertiblesRecursive[TestStructBasicStruct](conversion_type.Json()...),
	)

}

func TestStructBasic(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		setter      func() Binder
		error       error
		param       any
		isSet       bool
		paramTarget func() any
	}{
		{
			isSet: false,
			name:  "empty",
			setter: func() Binder {

				basic := &TestStructBasicStruct{}
				return basic.Binder()
			},
			paramTarget: func() any {

				return &TestStructBasicStruct{}
			},
			param: map[string]any{},
		},
		{
			name:  "success",
			isSet: true,
			setter: func() Binder {

				basic := &TestStructBasicStruct{}
				return basic.Binder()
			},
			paramTarget: func() any {

				return &TestStructBasicStruct{}
			},
			param: map[string]any{
				"string":         "str",
				"int":            1,
				"uint64":         1,
				"bool":           true,
				"anonString":     "anonString",
				"anonBoolean":    true,
				"anonStringPtr":  "anonString",
				"anonBooleanPtr": true,
				"slice":          []any{"str1", "str2"},
				"map": map[string]any{
					"A": 1,
					"B": 2,
				},
				"sub": map[string]any{
					"string": "str11",
					"int":    11,
				},
			},
		},
		{
			name:  "error",
			isSet: false,
			setter: func() Binder {

				basic := &TestStructBasicStruct{}
				return basic.Binder()
			},
			paramTarget: func() any {

				return &TestStructBasicStruct{}
			},
			param: map[string]any{
				"string":         1,
				"int":            "",
				"bool":           "",
				"anonString":     "anonString",
				"anonBoolean":    true,
				"anonStringPtr":  "anonString",
				"anonBooleanPtr": true,
				"slice":          []any{"str1", 1},
				"map": map[string]any{
					"A": 1,
					"B": "",
					"C": "",
				},
				"sub": map[string]any{
					"string": "str11",
					"int":    "11",
				},
			},
			error: errorss.NewErrors([]error{
				errors2.NewWithKey([]any{"int"}, errors2.NewTypeFromValue(0, "", nil)),
				errors2.NewWithKey([]any{"string"}, errors2.NewTypeFromValue("", float64(0), nil)),
				errors2.NewWithKey([]any{"bool"}, errors2.NewTypeFromValue(true, "", nil)),
				errors2.NewWithKey([]any{"slice"}, errorss.NewErrors([]error{
					errors2.NewWithKey([]any{1}, errors2.NewTypeFromValue("", float64(0), nil)),
				})),
				errors2.NewWithKey([]any{"map"}, errorss.NewErrors([]error{
					errors2.NewWithKey([]any{"B"}, errors2.NewTypeFromValue(0, "", nil)),
					errors2.NewWithKey([]any{"C"}, errors2.NewTypeFromValue(0, "", nil)),
				})),
				errors2.NewWithKey([]any{"sub"}, errorss.NewErrors([]error{
					errors2.NewWithKey([]any{"int"}, errors2.NewTypeFromValue(0, "", nil)),
				})),
			}),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder := testCase.setter()
			Json, err := json.Marshal(testCase.param)
			assert.NoError(t, err)

			Container, err := container.NewJson(Json)
			assert.NoError(t, err)

			jsonStruct := testCase.paramTarget()
			_ = json.Unmarshal(Json, jsonStruct)

			binderStruct := testCase.paramTarget()
			ok, err := binder.Set(binderStruct, Container)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, binderStruct, jsonStruct)
			}

		})
	}
}

func TestStructBasicDefault(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		setter func() (Binder, any)
		error  error
		isSet  bool
		expect any
	}{
		{
			isSet: true,
			name:  "empty",
			setter: func() (Binder, any) {

				return (&TestStructBasicStruct{}).Binder(), &TestStructBasicStruct{}
			},
			expect: &TestStructBasicStruct{
				String: "default",
				Int:    50,
				Uint64: lo.ToPtr[uint64](60),
				Bool:   true,
				Slice: []string{
					"default 1",
					"default 2",
				},
				Map: map[string]int{
					"default 1": 1,
					"default 2": 2,
				},
				Sub: TestStructBasicSub{
					String: "sub default",
					Int:    90,
				},
			},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder, param := testCase.setter()

			ok, err := binder.SetDefault(param)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, param, testCase.expect)
			}

		})
	}
}

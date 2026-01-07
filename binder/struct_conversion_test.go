package binder

import (
	"encoding/json"
	"testing"

	"github.com/aeralia/conversion/conversion"
	conversion_type "github.com/aeralia/conversion/type"
	"github.com/aeralia/http_binder/key"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type TestStructConversionStruct struct {
	String string      `json:"string"`
	Int    int         `json:"int"`
	Uint64 *uint64     `json:"uint64"`
	Slice  []int       `json:"slice"`
	Map    map[int]int `json:"map"`
}

func (this *TestStructConversionStruct) Binder() BinderT[TestStructConversionStruct] {

	return NewStructX(this, []Addressable{

		NewField(&this.Int, NewPrimitive[int](
			OptConversion[int](conversion.NewNumberFromString[int]()),
			OptParameter[int](key.New("int")),
		)),

		NewField(&this.String, NewPrimitive[string](
			OptConversion[string](conversion.NewStringFromNumber()),
			OptParameter[string](key.New("string")),
		)),

		NewField(&this.Uint64, Pointer[uint64](
			NewPrimitive[uint64](
				OptConversion[uint64](conversion.NewNumberFromString[uint64]()),
				OptParameter[uint64](key.New("uint64")),
			),
		)),

		NewField(&this.Slice, NewSlice[int](NewPrimitive[int](),
			OptConversion(conversion.NewSliceOfFromString(",", conversion.NewNumberFromString[int]())),
			OptParameter[[]int](key.New("slice")),
		)),

		NewField(&this.Map, NewMap[int, int](NewPrimitive[int](
			OptConversion(
				conversion.NewNumberFromString[int](),
			)),
			NewPrimitive[int](),
			OptConversion(conversion.NewMapOfFromString(
				",",
				":",
				conversion.NewNumberFromString[int](),
				conversion.NewNumberFromString[int](),
			)),
			OptParameter[map[int]int](key.New("map")),
		)),
	}, OptConvertiblesRecursive[TestStructConversionStruct](conversion_type.Json()...))

}

func TestStructConversion(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		setter      func() Binder
		error       error
		param       any
		paramTarget any
		expect      any
	}{
		{
			name: "success",
			setter: func() Binder {

				basic := &TestStructConversionStruct{}
				return basic.Binder()
			},
			paramTarget: &TestStructConversionStruct{},
			expect: &TestStructConversionStruct{
				String: "1",
				Int:    1,
				Uint64: lo.ToPtr(uint64(1)),
				Slice:  []int{1, 2},
				Map: map[int]int{
					1: 1,
					2: 2,
				},
			},
			param: map[string]any{
				"string": 1,
				"int":    "1",
				"uint64": 1,
				"slice":  "1,2",
				"map":    "1:1,2:2",
			},
		},
		{
			name: "normal value",
			setter: func() Binder {

				basic := &TestStructConversionStruct{}
				return basic.Binder()
			},
			paramTarget: &TestStructConversionStruct{},
			expect: &TestStructConversionStruct{
				String: "1",
				Int:    1,
				Uint64: lo.ToPtr(uint64(1)),
				Slice:  []int{1, 2},
				Map: map[int]int{
					1: 1,
					2: 2,
				},
			},
			param: map[string]any{
				"string": 1,
				"int":    "1",
				"uint64": 1,
				"slice":  []int{1, 2},
				"map": map[int]int{
					1: 1,
					2: 2,
				},
			},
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

			binderStruct := testCase.paramTarget
			ok, err := binder.Set(binderStruct, Container)

			if testCase.error != nil {

				errJsonTc, _ := json.Marshal(testCase.error)
				errJson, _ := json.Marshal(err)
				_ = errJsonTc
				_ = errJson
				assert.Equal(t, testCase.error, err)

			} else {

				assert.True(t, ok)
				assert.NoError(t, err)

				assert.Equal(t, binderStruct, testCase.expect)
			}

		})
	}
}

package binder

import (
	"encoding/json"
	"testing"

	conversion_type "github.com/aeralia/conversion/type"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/errors/errorss"
	"github.com/aeralia/http_binder/key"
	"github.com/aeralia/validator/errors"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestStructValidatorStruct struct {
	String string         `json:"string"`
	Int    int            `json:"int"`
	Uint64 *uint64        `json:"uint64"`
	Slice  []string       `json:"slice"`
	Map    map[string]int `json:"map"`
}

func (this *TestStructValidatorStruct) Binder() BinderT[TestStructValidatorStruct] {

	return NewStructX(this, []Addressable{

		NewField(&this.Int, NewPrimitive[int](
			OptValidator(validator.NewMinimum(0, true)),
			OptParameter[int](key.New("int")),
		)),

		NewField(&this.String, NewPrimitive[string](
			OptValidator(
				validator.NewStringsLength(validator.NewMinimum(0, true)),
			),
			OptParameter[string](key.New("string")),
		)),

		NewField(&this.Uint64, Pointer[uint64](
			NewPrimitive[uint64](
				OptValidator(validator.NewMinimum[uint64](0, true)),
			),
			OptValidator(validator.NewNotNil[uint64]()),
			OptParameter[*uint64](key.New("uint64")),
		)),

		NewField(&this.Slice, NewSlice[string](NewPrimitive[string](
			OptValidator(
				validator.NewStringsLength(validator.NewMinimum(0, true)),
			),
		),
			OptValidator(
				validator.NewSliceLength[string](validator.NewMinimum[int](0, true)),
			),
			OptParameter[[]string](key.New("slice")),
		)),

		NewField(&this.Map, NewMap[string, int](NewPrimitive[string](), NewPrimitive[int](
			OptValidator(
				validator.NewMinimum(0, true),
			),
		),
			OptValidator(
				validator.NewMapItem[string, int](
					validator.NewMinimum[int](0, true),
				),
				validator.NewMapKey[string, int](
					validator.NewStringsLength(validator.NewMinimum(0, true)),
				),
				validator.NewMapLength[string, int](validator.NewMinimum[int](0, true)),
			),

			OptParameter[map[string]int](key.New("map")),
		)),
	}, OptConvertiblesRecursive[TestStructValidatorStruct](conversion_type.Json()...))

}

func TestStructValidator(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		setter      func() Binder
		error       error
		param       any
		paramTarget func() any
	}{
		{
			name: "success",
			setter: func() Binder {

				basic := &TestStructValidatorStruct{}
				return basic.Binder()
			},
			paramTarget: func() any {

				return &TestStructValidatorStruct{}
			},
			param: map[string]any{
				"string": "str",
				"int":    1,
				"uint64": 1,
				"bool":   true,
				"slice":  []any{"str1", "str2"},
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
			name: "error item",
			setter: func() Binder {

				basic := &TestStructValidatorStruct{}
				return basic.Binder()
			},
			paramTarget: func() any {

				return &TestStructValidatorStruct{}
			},
			param: map[string]any{
				"string": "",
				"int":    0,
				"uint64": 0,
				"bool":   true,
				"slice":  []any{"", ""},
				"map": map[string]any{
					"A": 0,
					"B": 0,
				},
			},
			error: errorss.NewErrors([]error{
				errors2.NewWithKey([]any{"int"},
					errorss.NewErrors([]error{
						errors.NewValidator(
							validator.NewMinimum(0, true),
							0,
							nil,
							nil,
						),
					}),
				),
				errors2.NewWithKey([]any{"string"},
					errorss.NewErrors([]error{
						errors.NewValidator(
							validator.NewStringsLength(validator.NewMinimum(0, true)),
							"",
							nil,
							errors.NewValidator(
								validator.NewMinimum(0, true),
								0,
								nil,
								nil,
							),
						),
					}),
				),
				errors2.NewWithKey([]any{"uint64"},
					errorss.NewErrors([]error{
						errors.NewValidator(
							validator.NewMinimum[uint64](0, true),
							uint64(0),
							nil,
							nil,
						),
					}),
				),
				errors2.NewWithKey([]any{"slice"},
					errorss.NewErrors([]error{
						errors2.NewWithKey([]any{0},
							errorss.NewErrors([]error{
								errors.NewValidator(
									validator.NewStringsLength(validator.NewMinimum(0, true)),
									"",
									nil,
									errors.NewValidator(
										validator.NewMinimum(0, true),
										0,
										nil,
										nil,
									),
								),
							}),
						),
						errors2.NewWithKey([]any{1},
							errorss.NewErrors([]error{
								errors.NewValidator(
									validator.NewStringsLength(validator.NewMinimum(0, true)),
									"",
									nil,
									errors.NewValidator(
										validator.NewMinimum(0, true),
										0,
										nil,
										nil,
									),
								),
							}),
						),
					}),
				),
				errors2.NewWithKey([]any{"map"},
					errorss.NewErrors([]error{
						errors2.NewWithKey([]any{"A"},
							errorss.NewErrors([]error{
								errors.NewValidator(
									validator.NewMinimum(0, true),
									0,
									nil,
									nil,
								),
							}),
						),
						errors2.NewWithKey([]any{"B"},
							errorss.NewErrors([]error{
								errors.NewValidator(
									validator.NewMinimum(0, true),
									0,
									nil,
									nil,
								),
							}),
						),
					}),
				),
			}),
		},
		{
			name: "error size",
			setter: func() Binder {

				basic := &TestStructValidatorStruct{}
				return basic.Binder()
			},
			paramTarget: func() any {

				return &TestStructValidatorStruct{}
			},
			param: map[string]any{
				"string": "",
				"int":    0,
				"uint64": 0,
				"bool":   true,
				"slice":  []any{},
				"map":    map[string]any{},
			},
			error: errorss.NewErrors([]error{
				errors2.NewWithKey([]any{"int"},
					errorss.NewErrors([]error{
						errors.NewValidator(
							validator.NewMinimum(0, true),
							0,
							nil,
							nil,
						),
					}),
				),
				errors2.NewWithKey([]any{"string"},
					errorss.NewErrors([]error{
						errors.NewValidator(
							validator.NewStringsLength(validator.NewMinimum(0, true)),
							"",
							nil,
							errors.NewValidator(
								validator.NewMinimum(0, true),
								0,
								nil,
								nil,
							),
						),
					}),
				),
				errors2.NewWithKey([]any{"uint64"},
					errorss.NewErrors([]error{
						errors.NewValidator(
							validator.NewMinimum[uint64](0, true),
							uint64(0),
							nil,
							nil,
						),
					}),
				),
				errors2.NewWithKey([]any{"slice"},
					errorss.NewErrors([]error{
						errors.NewValidator(
							validator.NewSliceLength[string](validator.NewMinimum(0, true)),
							func() (res []string) { return }(),
							nil,
							errors.NewValidator(
								validator.NewMinimum(0, true),
								0,
								nil,
								nil,
							),
						),
					}),
				),
				errors2.NewWithKey([]any{"map"},
					errorss.NewErrors([]error{
						errors.NewValidator(
							validator.NewMapLength[string, int](validator.NewMinimum(0, true)),
							map[string]int{},
							nil,
							errors.NewValidator(
								validator.NewMinimum(0, true),
								0,
								nil,
								nil,
							),
						),
					}),
				),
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

				errJsonTc, _ := json.Marshal(testCase.error)
				errJson, _ := json.Marshal(err)
				_ = errJsonTc
				_ = errJson
				assert.Equal(t, testCase.error, err)

			} else {

				assert.True(t, ok)
				assert.NoError(t, err)

				assert.Equal(t, binderStruct, jsonStruct)
			}

		})
	}
}

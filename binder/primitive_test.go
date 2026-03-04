package binder

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/validator/errors"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type TestPrimitiveStruct struct {
	String  string  `json:"string"`
	Bool    bool    `json:"bool"`
	Int     int     `json:"int"`
	Int8    int8    `json:"int8"`
	Int16   int16   `json:"int16"`
	Int32   int32   `json:"int32"`
	Int64   int64   `json:"int64"`
	Uint    uint    `json:"uint"`
	Uint8   uint8   `json:"uint8"`
	Uint16  uint16  `json:"uint16"`
	Uint32  uint32  `json:"uint32"`
	Uint64  uint64  `json:"uint64"`
	Float32 float32 `json:"float32"`
	Float64 float64 `json:"float64"`
}

func TestPrimitive(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func() Bind
		instance any
		expect   any
		source   container.Get
		isSet    bool
		settable bool
	}{
		{
			name:     "success string",
			isSet:    true,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr("a"),
			settable: true,
			bindFn: func() Bind {

				binder, ok, err := AutoFromReflectType(reflect.TypeOf(""))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.OptionRecursive(
					OptTagKey([]string{"json"}),
					OptConversion(conversion.Json()...),
				)

				return binder

			},
			source: func() container.Get {

				bytes, err := json.Marshal("a")
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "success int8",
			isSet:    true,
			instance: lo.ToPtr[int8](0),
			expect:   lo.ToPtr[int8](8),
			settable: true,
			bindFn: func() Bind {

				binder, ok, err := AutoFromReflectType(reflect.TypeOf(int8(0)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.OptionRecursive(
					OptTagKey([]string{"json"}),
					OptConversion(conversion.Json()...),
				)

				return binder

			},
			source: func() container.Get {

				bytes, err := json.Marshal(8)
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "success float32",
			isSet:    true,
			instance: lo.ToPtr[float32](0),
			expect:   lo.ToPtr[float32](10.25),
			settable: true,
			bindFn: func() Bind {

				binder, ok, err := AutoFromReflectType(reflect.TypeOf(float32(0)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.OptionRecursive(
					OptTagKey([]string{"json"}),
					OptConversion(conversion.Json()...),
				)

				return binder

			},
			source: func() container.Get {

				bytes, err := json.Marshal(10.25)
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "invalid json string",
			isSet:    false,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr(""),
			settable: true,
			bindFn: func() Bind {

				binder, ok, err := AutoFromReflectType(reflect.TypeOf(""))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.OptionRecursive(
					OptTagKey([]string{"json"}),
					OptConversion(conversion.Json()...),
				)

				return binder
			},
			error: errors2.NewTypeFromValue("", []any{}, nil),
			source: func() container.Get {

				bytes, err := json.Marshal([]any{
					1, 2,
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "not settable",
			isSet:    true,
			instance: "",
			settable: false,
			bindFn: func() Bind {

				binder, ok, err := AutoFromReflectType(reflect.TypeOf(""))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.OptionRecursive(
					OptTagKey([]string{"json"}),
					OptConversion(conversion.Json()...),
				)

				return binder
			},
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr("abcde"),
			settable: true,
			bindFn: func() Bind {

				binder, ok, err := AutoFromReflectType(reflect.TypeOf(""))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.OptionRecursive(
					OptTagKey([]string{"json"}),
					OptConversion(conversion.Json()...),
				)
				binder.AddValidators([]validator.Validator{
					validator.NewStringsLength(validator.NewMinimum[int](5, false)),
				})

				return binder
			},

			source: func() container.Get {

				bytes, err := json.Marshal("abcde")
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "validator valid",
			isSet:    false,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr("abc"),
			settable: true,
			bindFn: func() Bind {

				binder, ok, err := AutoFromReflectType(reflect.TypeOf(""))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.OptionRecursive(
					OptTagKey([]string{"json"}),
					OptConversion(conversion.Json()...),
				)
				binder.AddValidators([]validator.Validator{
					validator.NewStringsLength(validator.NewMinimum[int](5, false)),
				})

				return binder
			},
			source: func() container.Get {

				bytes, err := json.Marshal("abc")
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
			error: errors2.Errors{
				errors.NewValidator(
					validator.NewStringsLength(validator.NewMinimum[int](5, false)),
					"abc",
					nil,
					errors.NewValidator(
						validator.NewMinimum[int](5, false),
						3,
						nil,
						nil,
					),
				),
			},
		},
		{
			name:     "converted",
			isSet:    true,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr("1,2"),
			settable: true,
			bindFn: func() (binder Bind) {

				{
					var ok bool
					var err error
					binder, ok, err = AutoFromReflectType(reflect.TypeOf(""))
					assert.NoError(t, err)
					assert.Equal(t, ok, true)
				}

				err := binder.OptionRecursive(
					OptTagKey([]string{"json"}),
					OptConversion(conversion.Json()...),
				)
				assert.NoError(t, err)

				binder.AddConversions([]conversion.Conversion{
					conversion.NewCallback[string](
						func(value any) bool {
							values, ok := value.([]any)
							if !ok {
								return false
							}
							for _, v := range values {
								_, ok = v.(string)
								if !ok {
									return false
								}
							}

							return true
						},
						nil,
						func(value any) (string, bool, error) {
							values, ok := value.([]any)
							if !ok {
								return "", false, nil
							}
							data := []string{}
							for _, v := range values {
								d, ok := v.(string)
								if !ok {
									return "", false, nil
								}
								data = append(data, d)
							}

							return strings.Join(data, ","), true, nil

						},
					),
				})

				return binder
			},
			source: func() container.Get {

				bytes, err := json.Marshal([]any{
					"1", "2",
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		//{
		//	name:     "converted",
		//	isSet:    true,
		//	instance: &TestSliceType{},
		//	expect: &TestSliceType{
		//		&frozenTime,
		//	},
		//	settable: true,
		//	bindFn: func(binder *Primitive[T]) {
		//
		//		_ = binder.OptionRecursive(func(node node.Node) error {
		//			b := node.(Bind)
		//			b.AddConversions([]conversion.Conversion{
		//				conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
		//				conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
		//			})
		//			b.AddConversions([]conversion.Conversion{
		//				conversion.NewCallback[TestSliceType](
		//					func(value any) bool {
		//
		//						_, ok := value.(string)
		//						return ok
		//					},
		//					func(value any) (TestSliceType, bool, error) {
		//						_, ok := value.(string)
		//						if !ok {
		//							return TestSliceType{}, false, nil
		//						}
		//
		//						times := TestSliceType{}
		//						for _, part := range strings.Split(value.(string), ",") {
		//							result, err := time.Parse(time.RFC3339, part)
		//							if err != nil {
		//								return nil, false, err
		//							}
		//							times = append(times, &result)
		//						}
		//
		//						return times, true, nil
		//					},
		//				),
		//			})
		//			return nil
		//		})
		//	},
		//	source: func() container.Get {
		//
		//		bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
		//		assert.NoError(t, err)
		//
		//		result, err := container.NewJson(bytes)
		//		assert.NoError(t, err)
		//		return result
		//	}(),
		//},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder := testCase.bindFn()

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok, err := binder.Set(testCase.instance, testCase.source)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.instance, testCase.expect)
			}

		})
	}

}

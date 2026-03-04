package binder

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/function/function"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestArrayReflectStruct [5]json.Unmarshaler

func TestArrayReflect(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*ArrayReflect)
		instance any
		expect   any
		source   container.Get
		isSet    bool
		settable bool
	}{
		{
			name:     "success",
			isSet:    true,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})
			},
			source: func() container.Get {

				bytes, err := json.Marshal([]any{
					frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "invalid json",
			isSet:    false,
			instance: &TestArrayReflectStruct{},
			expect:   &TestArrayReflectStruct{
				//&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})
			},
			source: func() container.Get {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "empty",
			isSet:    false,
			instance: &TestArrayReflectStruct{},
			expect:   &TestArrayReflectStruct{},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})
			},
			source: func() container.Get {

				bytes, err := json.Marshal([]any{})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "not settable",
			isSet:    true,
			instance: TestArrayReflectStruct{},
			settable: false,
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.validators.AddValidators([]validator.Validator{
					validator.NewCallback[TestArrayReflectStruct]("validator", func(validator TestArrayReflectStruct) error {
						return nil
					}),
				})
			},
			source: func() container.Get {

				bytes, err := json.Marshal([]any{
					frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "validator invalid",
			isSet:    false,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.validators.AddValidators([]validator.Validator{
					validator.NewCallback[TestArrayReflectStruct]("validator", func(validator TestArrayReflectStruct) error {
						return errors.New("intentional error")

					}),
					//validator.NewSliceLength[TestArrayReflectStruct](validator.NewMinimum[int](2, false)),
				})
			},
			error: errors2.Errors{
				errors.New("intentional error"),

				//errors.NewValidator(
				//	validator.NewSliceLength[TestArrayReflectStruct](validator.NewMinimum[int](2, false)),
				//	TestArrayReflectStruct{
				//		&frozenTime,
				//	},
				//	nil,
				//	errors.NewValidator(
				//		validator.NewMinimum[int](2, false),
				//		1,
				//		nil,
				//		nil,
				//	),
				//),
			},
			source: func() container.Get {

				bytes, err := json.Marshal([]any{
					frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "converted",
			isSet:    true,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					b.AddConversions([]conversion.Conversion{
						conversion.NewCallback[TestArrayReflectStruct](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							nil,
							func(value any) (TestArrayReflectStruct, bool, error) {
								_, ok := value.(string)
								if !ok {
									return TestArrayReflectStruct{}, false, nil
								}

								times := TestArrayReflectStruct{}
								for i, part := range strings.Split(value.(string), ",") {
									result, err := time.Parse(time.RFC3339, part)
									if err != nil {
										return TestArrayReflectStruct{}, false, err
									}
									times[i] = &result
								}

								return times, true, nil
							},
						),
					})
					return nil
				})
			},
			source: func() container.Get {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder, ok, err := AutoFromReflectType(reflect.TypeOf(TestArrayReflectStruct{}))
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.OptionRecursive(
				OptTagKey([]string{"json"}),
				OptConversion(conversion.Json()...),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*ArrayReflect))
			}

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok, err = binder.Set(testCase.instance, testCase.source)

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

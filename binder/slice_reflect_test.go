package binder

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/function/function"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/errors"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestSliceReflectStruct []json.Unmarshaler

func TestSliceReflect(t *testing.T) {

	//var T TestSliceReflectStruct
	//var S []json.Unmarshaler

	// ToS
	//func(TestSliceReflectStruct) {}(S)
	//func([]json.Unmarshaler) {}(T)
	//_, ToS := T.([]json.Unmarshaler)
	//_, SoT := S.(TestSliceReflectStruct)
	//
	//_ = ToS
	//_ = SoT

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*SliceReflect)
		instance any
		expect   any
		source   container.Get
		isSet    bool
		settable bool
	}{
		{
			name:     "success",
			isSet:    true,
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *SliceReflect) {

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
			instance: &TestSliceReflectStruct{},
			expect:   &TestSliceReflectStruct{
				//&frozenTime,
			},
			settable: true,
			bindFn: func(binder *SliceReflect) {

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
			instance: &TestSliceReflectStruct{},
			expect:   &TestSliceReflectStruct{},
			settable: true,
			bindFn: func(binder *SliceReflect) {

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
			instance: TestSliceReflectStruct{},
			settable: false,
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *SliceReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.AddValidators([]validator.Validator{
					validator.NewSliceLength[[]json.Unmarshaler](validator.NewMinimum[int](1, false)),
				})
				assert.Equal(t, 1, len(binder.Validators()))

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
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *SliceReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.validators.AddValidators([]validator.Validator{
					validator.NewSliceLength[TestSliceReflectStruct](validator.NewMinimum[int](2, false)),
				})
				assert.Equal(t, 1, len(binder.validators))

			},
			error: errors2.Errors{
				errors.NewValidator(
					validator.NewSliceLength[TestSliceReflectStruct](validator.NewMinimum[int](2, false)),
					TestSliceReflectStruct{
						&frozenTime,
					},
					nil,
					errors.NewValidator(
						validator.NewMinimum[int](2, false),
						1,
						nil,
						nil,
					),
				),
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
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *SliceReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					b.AddConversions([]conversion.Conversion{
						conversion.NewCallback[TestSliceReflectStruct](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							nil,
							func(value any) (TestSliceReflectStruct, bool, error) {
								_, ok := value.(string)
								if !ok {
									return TestSliceReflectStruct{}, false, nil
								}

								times := TestSliceReflectStruct{}
								for _, part := range strings.Split(value.(string), ",") {
									result, err := time.Parse(time.RFC3339, part)
									if err != nil {
										return nil, false, err
									}
									times = append(times, &result)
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

			binder, ok, err := AutoFromReflectType(reflect.TypeOf(TestSliceReflectStruct{}))
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.OptionRecursive(
				OptTagKey([]string{"json"}),
				OptConversion(conversion.Json()...),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*SliceReflect))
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

package binder

//
//import (
//	"encoding"
//	"encoding/json"
//	"reflect"
//	"testing"
//	"time"
//
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/errors/errors"
//	"github.com/aeralia/function/function"
//	"github.com/aeralia/reflection/node"
//	errors2 "github.com/aeralia/validator/errors"
//	"github.com/aeralia/validator/validator"
//	"github.com/aeralia/value/container"
//	"github.com/stretchr/testify/assert"
//)
//
//type TestAnyStruct struct {
//	Field any `json:"field"`
//}
//
//func TestAny(t *testing.T) {
//
//	t.Parallel()
//
//	testCases := []struct {
//		name     string
//		error    error
//		bind     Bind
//		instance any
//		expect   any
//		source   container.Get
//		isSet    bool
//	}{
//		{
//			name:     "basic",
//			isSet:    true,
//			instance: &TestAnyStruct{},
//			expect: &TestAnyStruct{
//				Field: map[string]any{
//					"1": "A",
//				},
//			},
//			bind: func() Bind {
//				Node, ok := node.NewAuto(reflect.TypeOf(TestAnyStruct{}))
//				assert.Equal(t, ok, true)
//
//				str, ok, err := Auto(Node)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				err = str.OptionRecursive(OptTagKey([]string{"json"}))
//				assert.NoError(t, err)
//
//				err = str.OptionRecursive(func(n node.Node) error {
//					bind, ok := n.(Bind)
//					if ok {
//						bind.AddConversions(conversion.Json())
//						bind.AddConversions([]conversion.Conversion{
//							conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
//							conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
//						})
//					}
//					return nil
//				})
//				assert.NoError(t, err)
//				return str
//
//			}(),
//			source: func() container.Get {
//
//				bytes, err := json.Marshal(map[string]any{
//					"field": map[string]any{
//						"1": "A",
//					},
//				})
//				assert.NoError(t, err)
//
//				result, err := container.NewJson(bytes)
//				assert.NoError(t, err)
//				return result
//			}(),
//		},
//		{
//			name:     "validated",
//			isSet:    true,
//			instance: &TestAnyStruct{},
//			expect: &TestAnyStruct{
//				Field: map[string]any{
//					"1": "A",
//				},
//			},
//			bind: func() Bind {
//				Node, ok := node.NewAuto(reflect.TypeOf(TestAnyStruct{}))
//				assert.Equal(t, ok, true)
//
//				str, ok, err := Auto(Node)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				err = str.OptionRecursive(OptTagKey([]string{"json"}))
//				assert.NoError(t, err)
//
//				str.AddValidators([]validator.Validator{validator.NewStringsLength(validator.NewMinimum[int](0, true))})
//				err = str.OptionRecursive(func(n node.Node) error {
//					bind, ok := n.(Bind)
//					if ok {
//						bind.AddConversions(conversion.Json())
//						bind.AddConversions([]conversion.Conversion{
//							conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
//							conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
//						})
//					}
//					return nil
//				})
//				assert.NoError(t, err)
//				return str
//
//			}(),
//			source: func() container.Get {
//
//				bytes, err := json.Marshal(map[string]any{
//					"field": map[string]any{
//						"1": "A",
//					},
//				})
//				assert.NoError(t, err)
//
//				result, err := container.NewJson(bytes)
//				assert.NoError(t, err)
//				return result
//			}(),
//		},
//		{
//			name:     "validated invalid",
//			isSet:    false,
//			instance: &TestAnyStruct{},
//			expect: &TestAnyStruct{
//				Field: nil,
//			},
//			error: errors.Map{
//				//errors.NewWithKey(
//				"field": errors.Errors{
//					errors2.NewValidator(
//						validator.NewStringsLength(validator.NewMinimum[int](0, true)),
//						"",
//						nil,
//						errors2.NewValidator(validator.NewMinimum[int](0, true), 0, nil, nil),
//					),
//				},
//				//),
//			},
//			bind: func() Bind {
//				Node, ok := node.NewAuto(reflect.TypeOf(TestAnyStruct{}))
//				assert.Equal(t, ok, true)
//
//				str, ok, err := Auto(Node)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				err = str.OptionRecursive(OptTagKey([]string{"json"}))
//				assert.NoError(t, err)
//
//				err = str.OptionRecursive(func(n node.Node) error {
//					bind, ok := n.(Bind)
//					if ok {
//						bind.AddValidators([]validator.Validator{validator.NewStringsLength(validator.NewMinimum[int](0, true))})
//						bind.AddConversions(conversion.Json())
//						bind.AddConversions([]conversion.Conversion{
//							conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
//							conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
//						})
//					}
//					return nil
//				})
//				assert.NoError(t, err)
//				return str
//
//			}(),
//			source: func() container.Get {
//
//				bytes, err := json.Marshal(map[string]any{
//					"field": "",
//				})
//				assert.NoError(t, err)
//
//				result, err := container.NewJson(bytes)
//				assert.NoError(t, err)
//				return result
//			}(),
//		},
//	}
//
//	for _, testCase := range testCases {
//
//		t.Run(testCase.name, func(t *testing.T) {
//
//			t.Parallel()
//
//			target := testCase.instance
//			N := testCase.bind
//			ok, err := N.Set(target, testCase.source)
//
//			if testCase.error != nil {
//
//				sTestCase, _ := json.Marshal(testCase.error)
//				sE, _ := json.Marshal(err)
//				_ = sTestCase
//				_ = sE
//				assert.Equal(t, testCase.isSet, ok)
//				assert.Equal(t, testCase.error, err)
//
//			} else {
//
//				assert.Equal(t, testCase.isSet, ok)
//				assert.NoError(t, err)
//
//				assert.Equal(t, target, testCase.expect)
//			}
//
//		})
//	}
//
//}
//
//func TestAnySettable(t *testing.T) {
//
//	t.Parallel()
//
//	testCases := []struct {
//		name     string
//		error    error
//		bind     Bind
//		value    any
//		settable bool
//	}{
//		{
//			name:     "registered",
//			settable: true,
//			value:    func() (result *map[string]encoding.TextUnmarshaler) { return }(),
//			bind: func() Bind {
//
//				Node, ok := node.NewAuto(reflect.TypeOf(map[string]encoding.TextUnmarshaler{}))
//				assert.Equal(t, ok, true)
//
//				str, ok, err := Auto(Node)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				err = str.OptionRecursive(OptTagKey([]string{"json"}))
//				assert.NoError(t, err)
//
//				return str
//
//			}(),
//		},
//		{
//			name:     "unregistered",
//			settable: true,
//			value:    func() (result *map[string]json.Unmarshaler) { return }(),
//			bind: func() Bind {
//
//				Node, ok := node.NewAuto(reflect.TypeOf(map[string]json.Unmarshaler{}))
//				assert.Equal(t, ok, true)
//
//				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				return str
//
//			}(),
//		},
//	}
//
//	for _, testCase := range testCases {
//
//		t.Run(testCase.name, func(t *testing.T) {
//
//			t.Parallel()
//
//			b := testCase.bind
//			ok := b.IsSettable(testCase.value)
//			assert.Equal(t, testCase.settable, ok)
//
//		})
//	}
//
//}

import (
	"reflect"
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

type TestAnyType any

func init() {

	RegisterFactory(NewAny)
}

func TestAny(t *testing.T) {

	//frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*Any)
		instance any
		expect   any
		source   container.Get
		isSet    bool
		settable bool
	}{
		{
			name:  "success",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect:   "str",
			settable: true,
			bindFn: func(binder *Any) {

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
				result, err := container.NewJsonFromValue("str")
				assert.NoError(t, err)
				return result
			}(),
		},
		//{
		//	name:     "invalid json",
		//	isSet:    false,
		//	instance: &TestAnyType{},
		//	expect:   &TestAnyType{
		//		//&frozenTime,
		//	},
		//	settable: true,
		//	bindFn: func(binder *Any) {
		//
		//		_ = binder.OptionRecursive(func(node node.Node) error {
		//			b := node.(Bind)
		//			b.AddConversions([]conversion.Conversion{
		//				conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
		//				conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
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
		//{
		//	name:     "empty",
		//	isSet:    false,
		//	instance: &TestAnyType{},
		//	expect:   &TestAnyType{},
		//	settable: true,
		//	bindFn: func(binder *Any) {
		//
		//		_ = binder.OptionRecursive(func(node node.Node) error {
		//			b := node.(Bind)
		//			b.AddConversions([]conversion.Conversion{
		//				conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
		//				conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
		//			})
		//			return nil
		//		})
		//	},
		//	source: func() container.Get {
		//
		//		bytes, err := json.Marshal([]any{})
		//		assert.NoError(t, err)
		//
		//		result, err := container.NewJson(bytes)
		//		assert.NoError(t, err)
		//		return result
		//	}(),
		//},
		{
			name:  "not settable",
			isSet: true,
			instance: func() any {
				var a any
				return a
			}(),
			settable: false,
		},
		{
			name:  "validator valid",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect: []any{
				"a", "b", "c",
			},
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.AddValidators([]validator.Validator{
					validator.NewSliceLength[[]any](validator.NewMinimum[int](1, false)),
				})

				assert.Equal(t, 1, len(binder.Validators()))
			},
			source: func() container.Get {

				result, err := container.NewJsonFromValue([]any{
					"a", "b", "c",
				})
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validator invalid",
			isSet: false,
			instance: func() any {
				var a any
				return &a
			}(),
			expect: []any{
				"a", "b", "c",
			},
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.AddValidators([]validator.Validator{
					validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
				})

				assert.Equal(t, 1, len(binder.Validators()))

			},
			error: errors2.Errors{
				errors.NewValidator(
					validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
					[]any{
						"a", "b", "c",
					},
					nil,
					errors.NewValidator(
						validator.NewMinimum[int](4, false),
						3,
						nil,
						nil,
					),
				),
			},
			source: func() container.Get {

				result, err := container.NewJsonFromValue([]string{
					"a", "b", "c",
				})
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "converted",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect: []string{
				"a", "b", "c",
			},
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					b.AddConversions([]conversion.Conversion{
						conversion.NewToAny(conversion.NewSliceFromString(",")),
					})
					return nil
				})
			},
			source: func() container.Get {

				result, err := container.NewJsonFromValue("a,b,c")
				assert.NoError(t, err)
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()
			var data any
			binder, ok, err := AutoFromReflectType(reflect.TypeOf(&data).Elem())
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.OptionRecursive(
				OptTagKey([]string{"json"}),
				OptConversion(conversion.Json()...),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*Any))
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

				assert.Equal(t, reflect.ValueOf(testCase.instance).Elem().Interface(), testCase.expect)
			}

		})
	}

}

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
//type TestInterfaceStruct struct {
//	Field json.Unmarshaler `json:"field"`
//}
//
//type TestInterfaceStructRegistered struct {
//	Field json.Unmarshaler `json:"field"`
//}
//
//func init() {
//
//	RegisterFactory(NewInterfaceReflect)
//}
//
//func TestInterface(t *testing.T) {
//
//	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)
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
//			name:     "reflect",
//			isSet:    true,
//			instance: &TestInterfaceStruct{},
//			expect: &TestInterfaceStruct{
//				Field: &frozenTime,
//			},
//			bind: func() Bind {
//
//				str, ok, err := AutoWithOptionRecursiveFromReflection(
//					reflect.TypeOf(TestInterfaceStruct{}),
//					OptTagKey([]string{"json"}),
//					func(n node.Node) error {
//						bind, ok := n.(Bind)
//						if ok {
//							bind.AddConversions(conversion.Json())
//							bind.AddConversions([]conversion.Conversion{
//								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
//								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
//							})
//						}
//						return nil
//					},
//				)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				return str
//
//			}(),
//			source: func() container.Get {
//
//				bytes, err := json.Marshal(map[string]any{
//					"field": frozenTime.Format(time.RFC3339),
//				})
//				assert.NoError(t, err)
//
//				result, err := container.NewJson(bytes)
//				assert.NoError(t, err)
//				return result
//			}(),
//		},
//		{
//			name:     "registered",
//			isSet:    true,
//			instance: &TestInterfaceStructRegistered{},
//			expect: &TestInterfaceStructRegistered{
//				Field: &frozenTime,
//			},
//			bind: func() Bind {
//
//				str, ok, err := AutoWithOptionRecursiveFromReflection(
//					reflect.TypeOf(TestInterfaceStructRegistered{}),
//					OptTagKey([]string{"json"}),
//					func(n node.Node) error {
//						bind, ok := n.(Bind)
//						if ok {
//							bind.AddConversions(conversion.Json())
//							bind.AddConversions([]conversion.Conversion{
//								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
//								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
//							})
//						}
//						return nil
//					},
//				)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				return str
//
//			}(),
//			source: func() container.Get {
//
//				bytes, err := json.Marshal(map[string]any{
//					"field": frozenTime.Format(time.RFC3339),
//				})
//				assert.NoError(t, err)
//
//				result, err := container.NewJson(bytes)
//				assert.NoError(t, err)
//				return result
//			}(),
//		},
//		{
//			name:     "registered validated",
//			isSet:    true,
//			instance: &TestInterfaceStructRegistered{},
//			expect: &TestInterfaceStructRegistered{
//				Field: &frozenTime,
//			},
//			bind: func() Bind {
//
//				str, ok, err := AutoWithOptionRecursiveFromReflection(
//					reflect.TypeOf(TestInterfaceStructRegistered{}),
//					OptTagKey([]string{"json"}),
//					func(n node.Node) error {
//						bind, ok := n.(Bind)
//						if ok {
//							bind.AddConversions(conversion.Json())
//							bind.AddConversions([]conversion.Conversion{
//								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
//								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
//							})
//						}
//						return nil
//					},
//				)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				return str
//
//			}(),
//			source: func() container.Get {
//
//				bytes, err := json.Marshal(map[string]any{
//					"field": frozenTime.Format(time.RFC3339),
//				})
//				assert.NoError(t, err)
//
//				result, err := container.NewJson(bytes)
//				assert.NoError(t, err)
//				return result
//			}(),
//		},
//		{
//			name:     "registered validated invalid",
//			isSet:    false,
//			instance: &TestInterfaceStructRegistered{},
//			expect: &TestInterfaceStructRegistered{
//				Field: nil,
//			},
//			error: errors.Map{
//				"field": errors.Errors{
//					errors2.NewValidator(validator.NewNotNil[time.Time](), func() (t *time.Time) { return }(), nil, nil),
//				},
//			},
//			bind: func() Bind {
//
//				str, ok, err := AutoWithOptionRecursiveFromReflection(
//					reflect.TypeOf(TestInterfaceStructRegistered{}),
//					OptTagKey([]string{"json"}),
//					func(n node.Node) error {
//						bind, ok := n.(Bind)
//						if ok {
//							bind.AddConversions(conversion.Json())
//							bind.AddConversions([]conversion.Conversion{
//								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
//								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
//							})
//							bind.AddValidators([]validator.Validator{
//								validator.NewNotNil[time.Time](),
//							})
//						}
//						return nil
//					},
//				)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				return str
//
//			}(),
//			source: func() container.Get {
//
//				bytes, err := json.Marshal(map[string]any{})
//				assert.NoError(t, err)
//
//				result, err := container.NewJson(bytes)
//				assert.NoError(t, err)
//				return result
//			}(),
//		},
//		{
//			name:     "unregistered validated",
//			isSet:    true,
//			instance: &TestInterfaceStruct{},
//			expect: &TestInterfaceStruct{
//				Field: &frozenTime,
//			},
//			bind: func() Bind {
//
//				str, ok, err := AutoWithOptionRecursiveFromReflection(
//					reflect.TypeOf(TestInterfaceStruct{}),
//					OptTagKey([]string{"json"}),
//					func(n node.Node) error {
//						bind, ok := n.(Bind)
//						if ok {
//							bind.AddConversions(conversion.Json())
//							bind.AddConversions([]conversion.Conversion{
//								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
//								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
//							})
//						}
//						return nil
//					},
//				)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				return str
//
//			}(),
//			source: func() container.Get {
//
//				bytes, err := json.Marshal(map[string]any{
//					"field": frozenTime.Format(time.RFC3339),
//				})
//				assert.NoError(t, err)
//
//				result, err := container.NewJson(bytes)
//				assert.NoError(t, err)
//				return result
//			}(),
//		},
//		{
//			name:     "unregistered validated invalid",
//			isSet:    false,
//			instance: &TestInterfaceStruct{},
//			expect: &TestInterfaceStruct{
//				Field: nil,
//			},
//			error: errors.Map{
//				"field": errors.Errors{
//					errors2.NewValidator(validator.NewNotNil[time.Time](), func() (t *time.Time) { return }(), nil, nil),
//				},
//			},
//			bind: func() Bind {
//
//				str, ok, err := AutoWithOptionRecursiveFromReflection(
//					reflect.TypeOf(TestInterfaceStruct{}),
//					OptTagKey([]string{"json"}),
//					func(n node.Node) error {
//						bind, ok := n.(Bind)
//						if ok {
//							bind.AddConversions(conversion.Json())
//							bind.AddConversions([]conversion.Conversion{
//								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
//								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
//							})
//							bind.AddValidators([]validator.Validator{
//								validator.NewNotNil[time.Time](),
//							})
//						}
//						return nil
//					},
//				)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				return str
//
//			}(),
//			source: func() container.Get {
//
//				bytes, err := json.Marshal(map[string]any{})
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
//func TestInterfaceSettable(t *testing.T) {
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
//			value:    func() (result *json.Unmarshaler) { return }(),
//			bind: func() Bind {
//
//				var iface json.Unmarshaler
//				str, ok, err := AutoWithOptionRecursiveFromReflection(
//					reflect.TypeOf(&iface).Elem(),
//					OptTagKey([]string{"json"}),
//				)
//				assert.NoError(t, err)
//				assert.Equal(t, ok, true)
//
//				return str
//
//			}(),
//		},
//		{
//			name:     "unregistered",
//			settable: true,
//			value:    func() (result *json.Unmarshaler) { return }(),
//			bind: func() Bind {
//
//				var iface json.Unmarshaler
//				str, ok, err := AutoWithOptionRecursiveFromReflection(
//					reflect.TypeOf(&iface).Elem(),
//					OptTagKey([]string{"json"}),
//				)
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
	"encoding/json"
	"errors"
	"reflect"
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

func TestInterfaceReflect(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(p *InterfaceReflect)
		instance any
		expect   any
		source   container.Get
		isSet    bool
		settable bool
	}{
		{
			name:  "success",
			isSet: true,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *InterfaceReflect) {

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
			name:  "invalid json",
			isSet: false,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			//expect:   &json.Unmarshaler{
			//	//&frozenTime,
			//},
			settable: true,
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})
			},
			error: errors.New("Time.UnmarshalJSON: input is not a JSON string"),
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
			name:  "empty",
			isSet: false,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			//expect:   &json.Unmarshaler{},
			settable: true,
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})
			},
			error: errors.New("Time.UnmarshalJSON: input is not a JSON string"),
			source: func() container.Get {

				bytes, err := json.Marshal(struct{}{})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "not settable",
			isSet: true,
			instance: func() (_ json.Unmarshaler) {
				var val json.Unmarshaler
				return val
			}(),
			settable: false,
		},
		{
			name:  "validator valid",
			isSet: true,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.validators.AddValidators([]validator.Validator{
					validator.NewNotNil[time.Time](),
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
			name:  "validator invalid",
			isSet: false,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.validators.AddValidators([]validator.Validator{
					//validator.NewNotNil[time.Time](),
					validator.NewCallback[json.Unmarshaler]("Time", func(t json.Unmarshaler) error {

						return errors.New("intentional error")
					}),
				})
			},
			error: errors2.Errors{
				errors.New("intentional error"),
				//errors.NewValidator(
				//validator.NewSliceLength[json.Unmarshaler](validator.NewMinimum[int](2, false)),
				//json.Unmarshaler{
				//	&frozenTime,
				//},
				//nil,
				//errors.NewValidator(
				//	validator.NewMinimum[int](2, false),
				//	1,
				//	nil,
				//	nil,
				//),
				//),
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
			name:  "converted",
			isSet: true,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					b.AddConversions([]conversion.Conversion{
						conversion.NewCallback[json.Unmarshaler](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							nil,
							func(value any) (json.Unmarshaler, bool, error) {
								str, ok := value.(string)
								if !ok {
									return nil, false, nil
								}

								times, err := time.Parse(time.RFC3339, str)
								if err != nil {
									return nil, false, err
								}

								return &times, true, nil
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

			var val *json.Unmarshaler
			binder, ok, err := AutoFromReflectType(reflect.TypeOf(val).Elem())
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.OptionRecursive(
				OptTagKey([]string{"json"}),
				OptConversion(conversion.Json()...),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*InterfaceReflect))
			}

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok = false
			if testCase.source != nil {
				ok, err = binder.Set(testCase.instance, testCase.source)
			} else {
				err = binder.Validate(testCase.instance)
			}

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t,
					testCase.expect,
					reflect.ValueOf(testCase.instance).Elem().Interface(),
				)
			}

		})
	}

}

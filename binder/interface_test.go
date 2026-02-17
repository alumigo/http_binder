package binder

import (
	"encoding"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/function/function"
	"github.com/aeralia/reflection/node"
	errors2 "github.com/aeralia/validator/errors"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestInterfaceStruct struct {
	Field json.Unmarshaler `json:"field"`
}

type TestInterfaceStructRegistered struct {
	Field encoding.TextUnmarshaler `json:"field"`
}

func init() {

	RegisterFactory(NewInterface[encoding.TextUnmarshaler])
}

func TestInterface(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bind     Bind
		instance any
		expect   any
		source   container.Get
		isSet    bool
	}{
		{
			name:     "reflect",
			isSet:    true,
			instance: &TestInterfaceStruct{},
			expect: &TestInterfaceStruct{
				Field: &frozenTime,
			},
			bind: func() Bind {

				str, ok, err := AutoWithOptionRecursiveFromReflection(
					reflect.TypeOf(TestInterfaceStruct{}),
					OptTagKey([]string{"json"}),
					func(n node.Node) error {
						bind, ok := n.(Bind)
						if ok {
							bind.AddConversions(conversion.Json())
							bind.AddConversions([]conversion.Conversion{
								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
							})
						}
						return nil
					},
				)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "registered",
			isSet:    true,
			instance: &TestInterfaceStructRegistered{},
			expect: &TestInterfaceStructRegistered{
				Field: &frozenTime,
			},
			bind: func() Bind {

				str, ok, err := AutoWithOptionRecursiveFromReflection(
					reflect.TypeOf(TestInterfaceStructRegistered{}),
					OptTagKey([]string{"json"}),
					func(n node.Node) error {
						bind, ok := n.(Bind)
						if ok {
							bind.AddConversions(conversion.Json())
							bind.AddConversions([]conversion.Conversion{
								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
							})
						}
						return nil
					},
				)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "registered validated",
			isSet:    true,
			instance: &TestInterfaceStructRegistered{},
			expect: &TestInterfaceStructRegistered{
				Field: &frozenTime,
			},
			bind: func() Bind {

				str, ok, err := AutoWithOptionRecursiveFromReflection(
					reflect.TypeOf(TestInterfaceStructRegistered{}),
					OptTagKey([]string{"json"}),
					func(n node.Node) error {
						bind, ok := n.(Bind)
						if ok {
							bind.AddConversions(conversion.Json())
							bind.AddConversions([]conversion.Conversion{
								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
							})
						}
						return nil
					},
				)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "registered validated invalid",
			isSet:    false,
			instance: &TestInterfaceStructRegistered{},
			expect: &TestInterfaceStructRegistered{
				Field: nil,
			},
			error: errors.Map{
				"field": errors.Errors{
					errors2.NewValidator(validator.NewNotNil[time.Time](), func() (t *time.Time) { return }(), nil, nil),
				},
			},
			bind: func() Bind {

				str, ok, err := AutoWithOptionRecursiveFromReflection(
					reflect.TypeOf(TestInterfaceStructRegistered{}),
					OptTagKey([]string{"json"}),
					func(n node.Node) error {
						bind, ok := n.(Bind)
						if ok {
							bind.AddConversions(conversion.Json())
							bind.AddConversions([]conversion.Conversion{
								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
							})
							bind.AddValidators([]validator.Validator{
								validator.NewNotNil[time.Time](),
							})
						}
						return nil
					},
				)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "unregistered validated",
			isSet:    true,
			instance: &TestInterfaceStruct{},
			expect: &TestInterfaceStruct{
				Field: &frozenTime,
			},
			bind: func() Bind {

				str, ok, err := AutoWithOptionRecursiveFromReflection(
					reflect.TypeOf(TestInterfaceStruct{}),
					OptTagKey([]string{"json"}),
					func(n node.Node) error {
						bind, ok := n.(Bind)
						if ok {
							bind.AddConversions(conversion.Json())
							bind.AddConversions([]conversion.Conversion{
								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
							})
						}
						return nil
					},
				)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "unregistered validated invalid",
			isSet:    false,
			instance: &TestInterfaceStruct{},
			expect: &TestInterfaceStruct{
				Field: nil,
			},
			error: errors.Map{
				"field": errors.Errors{
					errors2.NewValidator(validator.NewNotNil[time.Time](), func() (t *time.Time) { return }(), nil, nil),
				},
			},
			bind: func() Bind {

				str, ok, err := AutoWithOptionRecursiveFromReflection(
					reflect.TypeOf(TestInterfaceStruct{}),
					OptTagKey([]string{"json"}),
					func(n node.Node) error {
						bind, ok := n.(Bind)
						if ok {
							bind.AddConversions(conversion.Json())
							bind.AddConversions([]conversion.Conversion{
								conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
								conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
							})
							bind.AddValidators([]validator.Validator{
								validator.NewNotNil[time.Time](),
							})
						}
						return nil
					},
				)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{})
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

			target := testCase.instance
			N := testCase.bind
			ok, err := N.Set(target, testCase.source)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, target, testCase.expect)
			}

		})
	}

}

func TestInterfaceSettable(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bind     Bind
		value    any
		settable bool
	}{
		{
			name:     "registered",
			settable: true,
			value:    func() (result *encoding.TextUnmarshaler) { return }(),
			bind: func() Bind {

				var iface encoding.TextUnmarshaler
				str, ok, err := AutoWithOptionRecursiveFromReflection(
					reflect.TypeOf(&iface).Elem(),
					OptTagKey([]string{"json"}),
				)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
		},
		{
			name:     "unregistered",
			settable: true,
			value:    func() (result *json.Unmarshaler) { return }(),
			bind: func() Bind {

				var iface json.Unmarshaler
				str, ok, err := AutoWithOptionRecursiveFromReflection(
					reflect.TypeOf(&iface).Elem(),
					OptTagKey([]string{"json"}),
				)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			b := testCase.bind
			ok := b.IsSettable(testCase.value)
			assert.Equal(t, testCase.settable, ok)

		})
	}

}

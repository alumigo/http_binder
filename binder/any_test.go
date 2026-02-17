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

type TestAnyStruct struct {
	Field any `json:"field"`
}

func TestAny(t *testing.T) {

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
			name:     "basic",
			isSet:    true,
			instance: &TestAnyStruct{},
			expect: &TestAnyStruct{
				Field: map[string]any{
					"1": "A",
				},
			},
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestAnyStruct{}))
				assert.Equal(t, ok, true)

				str, ok, err := Auto(Node)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.OptionRecursive(OptTagKey([]string{"json"}))
				assert.NoError(t, err)

				err = str.OptionRecursive(func(n node.Node) error {
					bind, ok := n.(Bind)
					if ok {
						bind.AddConversions(conversion.Json())
						bind.AddConversions([]conversion.Conversion{
							conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
							conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
						})
					}
					return nil
				})
				assert.NoError(t, err)
				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": map[string]any{
						"1": "A",
					},
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "validated",
			isSet:    true,
			instance: &TestAnyStruct{},
			expect: &TestAnyStruct{
				Field: map[string]any{
					"1": "A",
				},
			},
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestAnyStruct{}))
				assert.Equal(t, ok, true)

				str, ok, err := Auto(Node)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.OptionRecursive(OptTagKey([]string{"json"}))
				assert.NoError(t, err)

				str.AddValidators([]validator.Validator{validator.NewStringsLength(validator.NewMinimum[int](0, true))})
				err = str.OptionRecursive(func(n node.Node) error {
					bind, ok := n.(Bind)
					if ok {
						bind.AddConversions(conversion.Json())
						bind.AddConversions([]conversion.Conversion{
							conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
							conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
						})
					}
					return nil
				})
				assert.NoError(t, err)
				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": map[string]any{
						"1": "A",
					},
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "validated invalid",
			isSet:    false,
			instance: &TestAnyStruct{},
			expect: &TestAnyStruct{
				Field: nil,
			},
			error: errors.Map{
				//errors.NewWithKey(
				"field": errors.Errors{
					errors2.NewValidator(
						validator.NewStringsLength(validator.NewMinimum[int](0, true)),
						"",
						nil,
						errors2.NewValidator(validator.NewMinimum[int](0, true), 0, nil, nil),
					),
				},
				//),
			},
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestAnyStruct{}))
				assert.Equal(t, ok, true)

				str, ok, err := Auto(Node)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.OptionRecursive(OptTagKey([]string{"json"}))
				assert.NoError(t, err)

				err = str.OptionRecursive(func(n node.Node) error {
					bind, ok := n.(Bind)
					if ok {
						bind.AddValidators([]validator.Validator{validator.NewStringsLength(validator.NewMinimum[int](0, true))})
						bind.AddConversions(conversion.Json())
						bind.AddConversions([]conversion.Conversion{
							conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
							conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
						})
					}
					return nil
				})
				assert.NoError(t, err)
				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": "",
				})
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

				sTestCase, _ := json.Marshal(testCase.error)
				sE, _ := json.Marshal(err)
				_ = sTestCase
				_ = sE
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

func TestAnySettable(t *testing.T) {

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
			value:    func() (result *map[string]encoding.TextUnmarshaler) { return }(),
			bind: func() Bind {

				Node, ok := node.NewAuto(reflect.TypeOf(map[string]encoding.TextUnmarshaler{}))
				assert.Equal(t, ok, true)

				str, ok, err := Auto(Node)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.OptionRecursive(OptTagKey([]string{"json"}))
				assert.NoError(t, err)

				return str

			}(),
		},
		{
			name:     "unregistered",
			settable: true,
			value:    func() (result *map[string]json.Unmarshaler) { return }(),
			bind: func() Bind {

				Node, ok := node.NewAuto(reflect.TypeOf(map[string]json.Unmarshaler{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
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

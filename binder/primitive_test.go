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
		bind     Bind
		instance func() any
		source   any
		isSet    bool
	}{
		{
			name:     "success",
			isSet:    true,
			instance: func() any { return &TestPrimitiveStruct{} },
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestPrimitiveStruct{}))
				assert.Equal(t, ok, true)

				str, ok, err := Auto(Node)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.OptionRecursive(OptTagKey([]string{"json"}))
				assert.NoError(t, err)

				_ = str.OptionRecursive(func(n node.Node) error {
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
				return str

			}(),
			source: map[string]any{
				"bool":    true,
				"int":     1,
				"int8":    2,
				"int16":   3,
				"int32":   4,
				"int64":   5,
				"uint":    6,
				"uint8":   7,
				"uint16":  8,
				"uint32":  9,
				"uint64":  10,
				"float32": 11.1,
				"float64": 12.2,
				"string":  "str",
			},
		},
		{
			name:     "validate valid",
			isSet:    true,
			instance: func() any { return &TestPrimitiveStruct{} },
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestPrimitiveStruct{}))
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

				str.(StructBind).FieldBinder(0).AddValidators([]validator.Validator{
					validator.NewStringsLength(validator.NewMinimum[int](0, false)),
				})

				assert.NoError(t, err)
				return str

			}(),
			source: map[string]any{
				"bool":    true,
				"int":     1,
				"int8":    2,
				"int16":   3,
				"int32":   4,
				"int64":   5,
				"uint":    6,
				"uint8":   7,
				"uint16":  8,
				"uint32":  9,
				"uint64":  10,
				"float32": 11.1,
				"float64": 12.2,
				"string":  "str",
			},
		},
		{
			name:     "validate invalid",
			isSet:    false,
			instance: func() any { return &TestPrimitiveStruct{} },
			error: errors.Map{
				"string": errors.Errors{
					errors2.NewValidator(
						validator.NewStringsLength(validator.NewMinimum[int](0, true)),
						"",
						nil,
						errors2.NewValidator(
							validator.NewMinimum[int](0, true),
							0,
							nil,
							nil,
						),
					),
				},
			},
			bind: func() Bind {

				str, ok, err := AutoWithOptionRecursiveFromReflection(
					reflect.TypeOf(TestPrimitiveStruct{}),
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

				str.(StructBind).FieldBinder(0).AddValidators([]validator.Validator{
					validator.NewStringsLength(validator.NewMinimum[int](0, true)),
				})

				assert.NoError(t, err)
				return str

			}(),
			source: map[string]any{
				"bool":    true,
				"int":     1,
				"int8":    2,
				"int16":   3,
				"int32":   4,
				"int64":   5,
				"uint":    6,
				"uint8":   7,
				"uint16":  8,
				"uint32":  9,
				"uint64":  10,
				"float32": 11.1,
				"float64": 12.2,
				"string":  "",
			},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			bytes, err := json.Marshal(testCase.source)
			assert.NoError(t, err)

			result, err := container.NewJson(bytes)
			assert.NoError(t, err)

			target := testCase.instance()
			N := testCase.bind
			ok, err := N.Set(target, result)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				targetJson := testCase.instance()
				err = json.Unmarshal(bytes, targetJson)
				assert.NoError(t, err)
				assert.Equal(t, target, targetJson)
			}

		})
	}
}

func TestPrimitiveSettable(t *testing.T) {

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

				str, ok, err := Auto(Node)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.OptionRecursive(OptTagKey([]string{"json"}))
				assert.NoError(t, err)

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

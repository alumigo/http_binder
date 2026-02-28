package binder

import (
	"encoding"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/function/function"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestSliceStruct struct {
	Field []json.Unmarshaler `json:"field"`
}

type TestSliceStructRegistered struct {
	Field []encoding.TextUnmarshaler `json:"field"`
}

func init() {

	RegisterFactory(NewSlice[encoding.TextUnmarshaler])
}

func TestSlice(t *testing.T) {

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
			instance: &TestSliceStruct{},
			expect: &TestSliceStruct{
				Field: []json.Unmarshaler{
					&frozenTime,
				},
			},
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestSliceStruct{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)
				assert.IsType(t, &SliceReflect{}, str.(*StructReflect).Field(0).Element())

				_ = str.OptionRecursive(func(n node.Node) error {
					bind := n.(Bind)
					bind.AddConversions(conversion.Json())
					bind.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})
				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": []any{
						frozenTime.Format(time.RFC3339),
					},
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
			instance: &TestSliceStructRegistered{},
			expect: &TestSliceStructRegistered{
				Field: []encoding.TextUnmarshaler{
					&frozenTime,
				},
			},
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestSliceStructRegistered{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)
				assert.IsType(t, &Slice[encoding.TextUnmarshaler]{}, str.(*StructReflect).Field(0).Element())

				_ = str.OptionRecursive(func(n node.Node) error {
					bind := n.(Bind)
					bind.AddConversions(conversion.Json())
					bind.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})
				return str

			}(),
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": []any{
						frozenTime.Format(time.RFC3339),
					},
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

func TestSliceSettable(t *testing.T) {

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
			value:    func() (result *[]encoding.TextUnmarshaler) { return }(),
			bind: func() Bind {

				Node, ok := node.NewAuto(reflect.TypeOf([]encoding.TextUnmarshaler{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
				assert.IsType(t, &Slice[encoding.TextUnmarshaler]{}, str)

				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
		},
		{
			name:     "unregistered",
			settable: true,
			value:    func() (result *[]json.Unmarshaler) { return }(),
			bind: func() Bind {

				Node, ok := node.NewAuto(reflect.TypeOf([]json.Unmarshaler{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
				assert.IsType(t, &SliceReflect{}, str)

				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
		},
		{
			name:     "registered fail",
			settable: false,
			value:    func() (result []encoding.TextUnmarshaler) { return }(),
			bind: func() Bind {

				Node, ok := node.NewAuto(reflect.TypeOf([]encoding.TextUnmarshaler{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
				assert.IsType(t, &Slice[encoding.TextUnmarshaler]{}, str)

				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
		},
		{
			name:     "unregistered fail",
			settable: false,
			value:    func() (result []json.Unmarshaler) { return }(),
			bind: func() Bind {

				Node, ok := node.NewAuto(reflect.TypeOf([]json.Unmarshaler{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
				assert.IsType(t, &SliceReflect{}, str)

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

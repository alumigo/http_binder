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

type TestMapStruct struct {
	Field map[string]json.Unmarshaler `json:"field"`
}

type TestMapStructRegistered struct {
	Field map[string]encoding.TextUnmarshaler `json:"field"`
}

func init() {

	RegisterFactory(NewMap[string, encoding.TextUnmarshaler])
}

func TestMap(t *testing.T) {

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
			instance: &TestMapStruct{},
			expect: &TestMapStruct{
				Field: map[string]json.Unmarshaler{
					"1": &frozenTime,
				},
			},
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestMapStruct{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoWithOptionRecursive(Node, OptTagKey([]string{"json"}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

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
			source: func() container.Get {

				bytes, err := json.Marshal(map[string]any{
					"field": map[string]any{
						"1": frozenTime.Format(time.RFC3339),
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
			instance: &TestMapStructRegistered{},
			expect: &TestMapStructRegistered{
				Field: map[string]encoding.TextUnmarshaler{
					"1": &frozenTime,
				},
			},
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestMapStructRegistered{}))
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
						"1": frozenTime.Format(time.RFC3339),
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

func TestMapSettable(t *testing.T) {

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

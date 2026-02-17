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
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type TestPointerStruct struct {
	Field *json.Unmarshaler `json:"field"`
}

type TestPointerStructRegistered struct {
	Field *encoding.TextUnmarshaler `json:"field"`
}

func init() {

	RegisterFactory(NewPointer[encoding.TextUnmarshaler])
}

func TestPointer(t *testing.T) {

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
			instance: &TestPointerStruct{},
			expect: &TestPointerStruct{
				Field: lo.ToPtr[json.Unmarshaler](json.Unmarshaler(&frozenTime)),
			},
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestPointerStruct{}))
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
			instance: &TestPointerStructRegistered{},
			expect: &TestPointerStructRegistered{
				Field: lo.ToPtr[encoding.TextUnmarshaler](encoding.TextUnmarshaler(&frozenTime)),
			},
			bind: func() Bind {
				Node, ok := node.NewAuto(reflect.TypeOf(TestPointerStructRegistered{}))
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

func TestPointerSettable(t *testing.T) {

	t.Parallel()
	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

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
			value:    func() (result **encoding.TextUnmarshaler) { return }(),
			bind: func() Bind {

				Node, ok := node.NewAuto(reflect.TypeOf(lo.ToPtr(encoding.TextUnmarshaler(&frozenTime))))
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
			value:    func() (result **json.Unmarshaler) { return }(),
			bind: func() Bind {

				Node, ok := node.NewAuto(reflect.TypeOf(lo.ToPtr(json.Unmarshaler(&frozenTime))))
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

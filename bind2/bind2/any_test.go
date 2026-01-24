package bind2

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
		source   container.Getter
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

				err = str.ApplyOptionsRecursively(OptTagKey([]string{"json"}))
				assert.NoError(t, err)

				_ = str.ApplyOptionsRecursively(OptApplyToBindAndField(func(bind Bind) error {
					bind.AddConversions(conversion.Json())
					bind.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				}))
				return str

			}(),
			source: func() container.Getter {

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

				err = str.ApplyOptionsRecursively(OptTagKey([]string{"json"}))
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

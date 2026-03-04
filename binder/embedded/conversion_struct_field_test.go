package embedded

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/binder/addressable"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestConversionStructFieldStruct struct {
	Slice []string `json:"slice"`
}

func (this *TestConversionStructFieldStruct) EmbeddedConversion() []addressable.Conversion {

	return []addressable.Conversion{
		addressable.NewConversion(&this.Slice,
			conversion.NewSliceFromString(","),
		),
	}
}

func TestConversionStructField(t *testing.T) {

	t.Parallel()

	var bind binder.Bind

	{
		iface := TestConversionStructFieldStruct{}
		Node, ok := node.NewAuto(reflect.TypeOf(iface))
		assert.Equal(t, ok, true)

		var err error
		bind, ok, err = binder.AutoWithOptionRecursive(Node, binder.OptTagKey([]string{"json"}))
		assert.NoError(t, err)
		assert.Equal(t, ok, true)

		err = bind.OptionRecursive(func(bind node.Node) error {

			b, ok := bind.(binder.Bind)
			if ok {
				b.AddConversions(conversion.Json())
			}
			return nil
		})
		assert.NoError(t, err)

		//observer.AddressableEmbeddedObserveStructField()

		err = bind.Option(ConversionStructField)
		assert.NoError(t, err)
	}

	testCases := []struct {
		name   string
		error  error
		expect *TestConversionStructFieldStruct
		source any
		isSet  bool
	}{
		{
			name:  "valid slice",
			isSet: true,
			expect: &TestConversionStructFieldStruct{
				Slice: []string{"a", "b", "c"},
			},
			source: map[string]any{
				"slice": []string{"a", "b", "c"},
			},
		},
		{
			name:  "valid string",
			isSet: true,
			expect: &TestConversionStructFieldStruct{
				Slice: []string{"a", "b", "c"},
			},
			source: map[string]any{
				"slice": "a,b,c",
			},
		},
		{
			name:  "invalid",
			isSet: false,
			source: map[string]any{
				"primitive": "abcd",
				"slice":     []int{1, 2, 3, 4, 5, 6},
			},
			error: errors.Map{

				"slice": errors.Map{
					0: errors.NewTypeFromValue("", float64(1), nil),
					1: errors.NewTypeFromValue("", float64(1), nil),
					2: errors.NewTypeFromValue("", float64(1), nil),
					3: errors.NewTypeFromValue("", float64(1), nil),
					4: errors.NewTypeFromValue("", float64(1), nil),
					5: errors.NewTypeFromValue("", float64(1), nil),
				},
			},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			bytes, err := json.Marshal(testCase.source)
			assert.NoError(t, err)

			source, err := container.NewJson(bytes)
			assert.NoError(t, err)

			target := &TestConversionStructFieldStruct{}

			ok, err := bind.Set(target, source)

			assert.Equal(t, testCase.isSet, ok)

			if err != nil {

				assert.Equal(t, testCase.error, err)

			} else {

				assert.NoError(t, err)

				assert.Equal(t, target, testCase.expect)
			}

		})
	}

}

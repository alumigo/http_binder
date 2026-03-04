package embedded

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/binder/addressable"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestOptionStruct struct {
	Slice []string `json:"slice"`
}

func (this *TestOptionStruct) EmbeddedOption() []addressable.Option {

	return []addressable.Option{
		addressable.NewOption(this,
			binder.OptConversion(
				conversion.NewCallback[TestOptionStruct](
					func(value any) bool {
						_, ok := value.(string)
						return ok
					},
					nil,
					func(value any) (result TestOptionStruct, ok bool, err error) {

						var str string
						str, ok = value.(string)
						if ok {
							return TestOptionStruct{
								Slice: strings.Split(str, ","),
							}, ok, nil
						}
						return
					},
				),
			),
		),
	}
}

func TestOptionZ(t *testing.T) {

	t.Parallel()

	var bind binder.Bind

	{
		iface := TestOptionStruct{}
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

		err = bind.Option(Option)
		assert.NoError(t, err)
	}

	testCases := []struct {
		name   string
		error  error
		expect *TestOptionStruct
		source any
		isSet  bool
	}{
		{
			name:  "valid slice",
			isSet: true,
			expect: &TestOptionStruct{
				Slice: []string{"a", "b", "c"},
			},
			source: map[string]any{
				"slice": []string{"a", "b", "c"},
			},
		},
		{
			name:  "valid string",
			isSet: true,
			expect: &TestOptionStruct{
				Slice: []string{"a", "b", "c"},
			},
			source: "a,b,c",
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			bytes, err := json.Marshal(testCase.source)
			assert.NoError(t, err)

			source, err := container.NewJson(bytes)
			assert.NoError(t, err)

			target := &TestOptionStruct{}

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

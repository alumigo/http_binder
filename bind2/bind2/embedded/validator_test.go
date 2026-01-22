package embedded

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/bind2/bind2"
	"github.com/aeralia/http_binder/bind2/bind2/option"
	"github.com/aeralia/reflection/node"
	errors2 "github.com/aeralia/validator/errors"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestValidatorStruct struct {
	Primitive string `json:"primitive"`
	Slice     []int  `json:"slice"`
}

func (this *TestValidatorStruct) Validator() []Addressable {

	return []Addressable{

		NewValidator(&this.Primitive,
			validator.NewStringsLength(validator.NewMinimum(5, true)),
		),

		NewValidator(&this.Slice,
			validator.NewSliceItem[int](validator.NewMinimum(0, true)),
			validator.NewSliceLength[int](validator.NewMaximum(5, true)),
		),
	}
}

func TestValidator(t *testing.T) {

	t.Parallel()

	var bind bind2.Bind

	{
		iface := TestValidatorStruct{}
		Node, ok := node.NewAuto(reflect.TypeOf(iface))
		assert.Equal(t, ok, true)

		var err error
		bind, ok, err = bind2.Auto(Node, []bind2.Option{option.TagKey([]string{"json"})})
		assert.NoError(t, err)
		assert.Equal(t, ok, true)

		bind.AddConversionsNested(conversion.Json())
		err = bind.ApplyOption([]bind2.Option{Embedded(ValidatorUnpack)})
		assert.NoError(t, err)
	}

	testCases := []struct {
		name   string
		error  error
		expect *TestValidatorStruct
		source any
		isSet  bool
	}{
		{
			name:  "valid",
			isSet: true,
			expect: &TestValidatorStruct{
				Primitive: "abcdef",
				Slice:     []int{1, 2, 3},
			},
			source: map[string]any{
				"primitive": "abcdef",
				"slice":     []int{1, 2, 3},
			},
		},
		{
			name:  "invalid",
			isSet: false,
			source: map[string]any{
				"primitive": "abcd",
				"slice":     []int{1, 2, 3, 4, 5, 6},
			},
			error: errors.Errors{
				errors.NewWithKey([]any{"primitive"}, errors.Errors{
					errors2.NewValidator(validator.NewStringsLength(validator.NewMinimum(5, true)), "abcd", nil,
						errors2.NewValidator(validator.NewMinimum(5, true), 4, nil, nil),
					),
				}),
				errors.NewWithKey([]any{"slice"}, errors.Errors{
					errors2.NewValidator(validator.NewSliceLength[int](validator.NewMaximum(5, true)), []int{1, 2, 3, 4, 5, 6}, nil,
						errors2.NewValidator(validator.NewMaximum(5, true), 6, nil, nil),
					),
				}),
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

			target := &TestValidatorStruct{}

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

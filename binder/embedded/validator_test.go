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
	errors2 "github.com/aeralia/validator/errors"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestValidatorStruct struct {
	Primitive string         `json:"primitive"`
	Slice     []int          `json:"slice"`
	Map       map[int]string `json:"map"`
}

func (this *TestValidatorStruct) EmbeddedValidator() []addressable.Validator {

	return []addressable.Validator{
		addressable.NewValidator(this,
			validator.NewCallback[TestValidatorStruct](
				"validator",
				func(data TestValidatorStruct) error {

					return errors.NewMap(map[any]error{
						"primitive": validator.NewStringsLength(validator.NewMinimum(5, true)).Validate(data.Primitive),
						"slice": validator.Validators{
							validator.NewSliceItem[[]int](validator.NewMinimum(0, true)),
							validator.NewSliceLength[[]int](validator.NewMaximum(5, true)),
						}.Validate(data.Slice),
					})
				},
			),
		),
	}
}

func TestValidator(t *testing.T) {

	t.Parallel()

	var bind binder.Bind

	{
		iface := TestValidatorStruct{}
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

		err = bind.Option(ValidatorResolver)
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
			expect: &TestValidatorStruct{
				Primitive: "abcd",
				Slice:     []int{1, 2, 3, 4, 5, 6},
			},
			source: map[string]any{
				"primitive": "abcd",
				"slice":     []int{1, 2, 3, 4, 5, 6},
			},
			error: errors.Errors{
				errors.Map{
					"primitive": errors2.NewValidator(validator.NewStringsLength(validator.NewMinimum(5, true)), "abcd", nil,
						errors2.NewValidator(validator.NewMinimum(5, true), 4, nil, nil),
					),
					"slice": errors.Errors{
						errors2.NewValidator(
							validator.NewSliceLength[[]int](
								validator.NewMaximum(5, true),
							),
							[]int{1, 2, 3, 4, 5, 6}, nil,
							errors2.NewValidator(
								validator.NewMaximum(5, true), 6, nil, nil,
							),
						),
					},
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

package binder

import (
	"reflect"
	"testing"
	"time"

	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/function/function"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/errors"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

func TestAny(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*Any)
		instance any
		expect   any
		source   container.Get
		isSet    bool
		settable bool
	}{
		{
			name:  "success",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect:   "str",
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})
			},
			source: func() container.Get {
				result, err := container.NewJsonFromValue("str")
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "not settable",
			isSet: true,
			instance: func() any {
				var a any
				return a
			}(),
			settable: false,
		},
		{
			name:  "validator valid",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect: []any{
				"a", "b", "c",
			},
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.AddValidators([]validator.Validator{
					validator.NewSliceLength[[]any](validator.NewMinimum[int](1, false)),
				})

				assert.Equal(t, 1, len(binder.Validators()))
			},
			source: func() container.Get {

				result, err := container.NewJsonFromValue([]any{
					"a", "b", "c",
				})
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validator invalid",
			isSet: false,
			instance: func() any {
				var a any
				return &a
			}(),
			expect: []any{
				"a", "b", "c",
			},
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.AddValidators([]validator.Validator{
					validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
				})

				assert.Equal(t, 1, len(binder.Validators()))

			},
			error: errors2.Errors{
				errors.NewValidator(
					validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
					[]any{
						"a", "b", "c",
					},
					nil,
					errors.NewValidator(
						validator.NewMinimum[int](4, false),
						3,
						nil,
						nil,
					),
				),
			},
			source: func() container.Get {

				result, err := container.NewJsonFromValue([]string{
					"a", "b", "c",
				})
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "converted",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect: []string{
				"a", "b", "c",
			},
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					b.AddConversions([]conversion.Conversion{
						conversion.NewToAny(conversion.NewSliceFromString(",")),
					})
					return nil
				})
			},
			source: func() container.Get {

				result, err := container.NewJsonFromValue("a,b,c")
				assert.NoError(t, err)
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()
			var data any
			binder, ok, err := AutoFromReflectType(reflect.TypeOf(&data).Elem())
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.OptionRecursive(
				OptTagKey([]string{"json"}),
				OptConversion(conversion.Json()...),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*Any))
			}

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok, err = binder.Set(testCase.instance, testCase.source)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, reflect.ValueOf(testCase.instance).Elem().Interface(), testCase.expect)
			}

		})
	}

}

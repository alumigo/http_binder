package binder

import (
	"encoding"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/function/function"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func init() {

	RegisterFactory(NewPointer[encoding.TextUnmarshaler])
}

func TestPointer(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*Pointer[encoding.TextUnmarshaler])
		instance any
		expect   any
		source   container.Get
		isSet    bool
		settable bool
	}{
		{
			name:     "success",
			isSet:    true,
			instance: lo.ToPtr(new(encoding.TextUnmarshaler)),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *Pointer[encoding.TextUnmarshaler]) {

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

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		//{
		//	name:     "invalid json",
		//	isSet:    false,
		//	instance: lo.ToPtr(new(encoding.TextUnmarshaler)),
		//	expect:   &frozenTime,
		//	settable: true,
		//	bindFn: func(binder *Pointer[encoding.TextUnmarshaler]) {
		//
		//		_ = binder.OptionRecursive(func(node node.Node) error {
		//			b := node.(Bind)
		//			b.AddConversions([]conversion.Conversion{
		//				conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
		//				conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
		//			})
		//			return nil
		//		})
		//	},
		//	source: func() container.Get {
		//
		//		bytes, err := json.Marshal(map[string]any{})
		//		assert.NoError(t, err)
		//
		//		result, err := container.NewJson(bytes)
		//		assert.NoError(t, err)
		//		return result
		//	}(),
		//},
		{
			name:     "empty",
			isSet:    false,
			instance: lo.ToPtr(new(encoding.TextUnmarshaler)),
			expect:   nil,
			settable: true,
			bindFn: func(binder *Pointer[encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})
			},
			//source: func() container.Get {
			//
			//	bytes, err := json.Marshal([]any{})
			//	assert.NoError(t, err)
			//
			//	result, err := container.NewJson(bytes)
			//	assert.NoError(t, err)
			//	return result
			//}(),
		},
		{
			name:     "not settable",
			isSet:    true,
			instance: new(encoding.TextUnmarshaler),
			settable: false,
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: lo.ToPtr(new(encoding.TextUnmarshaler)),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *Pointer[encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.AddValidators([]validator.Validator{
					validator.NewNotNil[time.Time](),
				})
			},
			source: func() container.Get {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "validator invalid",
			isSet:    false,
			instance: lo.ToPtr(new(encoding.TextUnmarshaler)),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *Pointer[encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					return nil
				})

				binder.AddValidators([]validator.Validator{
					validator.NewNotNil[time.Time](),
				})
			},
			error: errors.New("Time.UnmarshalJSON: input is not a JSON string"),
			source: func() container.Get {

				bytes, err := json.Marshal([]any{
					frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := container.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "converted",
			isSet:    true,
			instance: lo.ToPtr(new(encoding.TextUnmarshaler)),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *Pointer[encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node node.Node) error {
					b := node.(Bind)
					b.AddConversions([]conversion.Conversion{
						conversion.NewPointerDereference[time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]()),
					})
					b.AddConversions([]conversion.Conversion{
						conversion.NewCallback[*encoding.TextUnmarshaler](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							nil,
							func(value any) (*encoding.TextUnmarshaler, bool, error) {
								data, ok := value.(string)
								if !ok {
									return nil, false, nil
								}

								result, err := time.Parse(time.RFC3339, data)
								if err != nil {
									return nil, false, err
								}

								var iface encoding.TextUnmarshaler
								iface = &result

								return &iface, true, nil
							},
						),
					})
					return nil
				})
			},
			source: func() container.Get {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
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

			binder, ok, err := AutoFromReflectType(reflect.TypeOf(new(encoding.TextUnmarshaler)))
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.OptionRecursive(
				OptTagKey([]string{"json"}),
				OptConversion(conversion.Json()...),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*Pointer[encoding.TextUnmarshaler]))
			}

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok = false
			if testCase.source != nil {
				ok, err = binder.Set(testCase.instance, testCase.source)
			} else {
				err = binder.Validate(testCase.instance)
			}

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				instance := reflect.ValueOf(testCase.instance).Elem().Elem().Interface()

				assert.Equal(t, testCase.expect, instance)
			}

		})
	}

}

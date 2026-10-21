package binder

//
//import (
//	"encoding/json"
//	"reflect"
//	"testing"
//
//	"github.com/alumigo/conversion"
//	"github.com/alumigo/errors"
//	"github.com/alumigo/http_binder/binder/addressable"
//	"github.com/alumigo/schema"
//	"github.com/alumigo/sonic/data"
//	"github.com/stretchr/testify/assert"
//)
//
//type StructFieldConversionTest struct {
//	Slice []string `json:"slice"`
//}
//
//func (this *StructFieldConversionTest) EmbeddedConversion() []addressable.Conversion {
//
//	return []addressable.Conversion{
//		addressable.NewConversion(&this.Slice,
//			conversion.NewSliceFromString[[]string](","),
//		),
//	}
//}
//
//func TestStructFieldConversion(t *testing.T) {
//
//	t.Parallel()
//
//	var bind Bind
//
//	{
//		iface := StructFieldConversionTest{}
//		Node, ok := schema.NewAuto(reflect.TypeOf(iface))
//		assert.Equal(t, ok, true)
//
//		var err error
//		bind, ok, err = AutoWithOptionRecursive(Node, OptionTagKey([]string{"json"}))
//		assert.NoError(t, err)
//		assert.Equal(t, ok, true)
//
//		err = bind.OptionRecursive(func(bind schema.Node) error {
//
//			b, ok := bind.(Bind)
//			if ok {
//				b.AddConversions(conversion.Json())
//			}
//			return nil
//		})
//		assert.NoError(t, err)
//
//		err = bind.Option(OptionEmbeddedConversionStructField)
//		assert.NoError(t, err)
//	}
//
//	testCases := []struct {
//		name   string
//		error  error
//		expect *StructFieldConversionTest
//		source any
//		isSet  bool
//	}{
//		{
//			name:  "valid slice",
//			isSet: true,
//			expect: &StructFieldConversionTest{
//				Slice: []string{"a", "b", "c"},
//			},
//			source: map[string]any{
//				"slice": []string{"a", "b", "c"},
//			},
//		},
//		{
//			name:  "valid string",
//			isSet: true,
//			expect: &StructFieldConversionTest{
//				Slice: []string{"a", "b", "c"},
//			},
//			source: map[string]any{
//				"slice": "a,b,c",
//			},
//		},
//		{
//			name:  "invalid",
//			isSet: false,
//			source: map[string]any{
//				"primitive": "abcd",
//				"slice":     []int{1, 2, 3, 4, 5, 6},
//			},
//			error: errors.Map{
//
//				"slice": errors.Map{
//					0: errors.NewTypeFromValue("", float64(1), nil),
//					1: errors.NewTypeFromValue("", float64(1), nil),
//					2: errors.NewTypeFromValue("", float64(1), nil),
//					3: errors.NewTypeFromValue("", float64(1), nil),
//					4: errors.NewTypeFromValue("", float64(1), nil),
//					5: errors.NewTypeFromValue("", float64(1), nil),
//				},
//			},
//		},
//	}
//
//	for _, testCase := range testCases {
//
//		t.Run(testCase.name, func(t *testing.T) {
//
//			t.Parallel()
//
//			bytes, err := json.Marshal(testCase.source)
//			assert.NoError(t, err)
//
//			source, err := data.NewJson(bytes)
//			assert.NoError(t, err)
//
//			target := &StructFieldConversionTest{}
//
//			ok, err := bind.Set(target, source)
//
//			assert.Equal(t, testCase.isSet, ok)
//
//			if err != nil {
//
//				assert.Equal(t, testCase.error, err)
//
//			} else {
//
//				assert.NoError(t, err)
//
//				assert.Equal(t, target, testCase.expect)
//			}
//
//		})
//	}
//
//}

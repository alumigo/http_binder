package binder2

import (
	"encoding/json"
	"testing"

	conversion_type "github.com/aeralia/conversion/type"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/errors/errorss"
	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestNestedStruct struct {
	TestNestedAnonymous
	*TestNestedAnonymousPtr
}

func (this *TestNestedStruct) Schema() Schema[TestNestedStruct] {

	this.TestNestedAnonymousPtr = &TestNestedAnonymousPtr{}

	r := NewStruct(this, []Addressable{
		Field(&this.AnonString, NewPrimitive[string](),
			key.New("anonString"),
		),

		Field(&this.AnonBoolean, NewPrimitive[bool](),
			key.New("anonBoolean"),
		),

		Field(&this.AnonStringPtr, NewPrimitive[string](),
			key.New("anonStringPtr"),
		),

		Field(&this.AnonBooleanPtr, NewPrimitive[bool](),
			key.New("anonBooleanPtr"),
		),
	}, ConvertiblesRecursive[TestNestedStruct](conversion_type.Json()...))

	return r
}

type TestNestedAnonymous struct {
	AnonString  string `json:"anonString,omitempty"`
	AnonBoolean bool   `json:"anonBoolean,omitempty"`
}

func (this *TestNestedAnonymous) Schema() Schema[TestNestedAnonymous] {

	r := NewStruct(this, []Addressable{

		Field(&this.AnonString, NewPrimitive[string](),
			key.New("anonString"),
		),

		Field(&this.AnonBoolean, NewPrimitive[bool](),
			key.New("anonBoolean"),
		),
	}, ConvertiblesRecursive[TestNestedAnonymous](conversion_type.Json()...))

	return r
}

type TestNestedAnonymousPtr struct {
	AnonStringPtr  string `json:"anonStringPtr,omitempty"`
	AnonBooleanPtr bool   `json:"anonBooleanPtr,omitempty"`
}

func (this *TestNestedAnonymousPtr) Schema() Schema[TestNestedAnonymousPtr] {

	r := NewStruct(this, []Addressable{

		Field(&this.AnonStringPtr, NewPrimitive[string](),
			key.New("anonString"),
		),

		Field(&this.AnonBooleanPtr, NewPrimitive[bool](),
			key.New("anonBoolean"),
		),
	}, ConvertiblesRecursive[TestNestedAnonymousPtr](conversion_type.Json()...))

	return r
}

func TestNested(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		setter      func() Setter
		error       error
		param       any
		paramTarget func() any
	}{
		{
			name: "success",
			setter: func() Setter {

				basic := &TestNestedStruct{}
				return basic.Schema()
			},
			paramTarget: func() any {

				return &TestNestedStruct{}
			},
			param: map[string]any{
				"anonString":     "anonString",
				"anonBoolean":    true,
				"anonStringPtr":  "anonStringPtr",
				"anonBooleanPtr": true,
			},
		},
		{
			name: "error",
			setter: func() Setter {

				basic := &TestNestedStruct{}
				return basic.Schema()
			},
			paramTarget: func() any {

				return &TestNestedStruct{}
			},
			param: map[string]any{
				"anonString":     1,
				"anonBoolean":    true,
				"anonStringPtr":  "anonStringPtr",
				"anonBooleanPtr": 1,
			},
			error: errorss.NewErrors([]error{
				errors2.NewWithKey([]any{"anonString"}, errors2.NewTypeFromValue("", float64(0), nil)),
				errors2.NewWithKey([]any{"anonBooleanPtr"}, errors2.NewTypeFromValue(true, float64(0), nil)),
			}),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			schema := testCase.setter()
			Json, err := json.Marshal(testCase.param)
			assert.NoError(t, err)

			Container, err := container.NewJson(Json)
			assert.NoError(t, err)

			jsonStruct := testCase.paramTarget()
			_ = json.Unmarshal(Json, jsonStruct)
			//assert.NoError(t, err)

			binderStruct := testCase.paramTarget()
			ok, err := schema.Set(binderStruct, Container, nil)

			if testCase.error != nil {

				assert.Equal(t, testCase.error, err)

			} else {

				assert.True(t, ok)
				assert.NoError(t, err)

				assert.Equal(t, binderStruct, jsonStruct)
			}

		})
	}
}

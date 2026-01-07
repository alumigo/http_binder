package binder

import (
	"encoding/json"
	"testing"

	conversion_type "github.com/aeralia/conversion/type"
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/errors/errorss"
	"github.com/aeralia/http_binder/key"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestStructEmbeddedFieldStruct struct {
	TestStructEmbeddedFieldAnonymous
	*TestStructEmbeddedFieldAnonymousPtr
}

func (this *TestStructEmbeddedFieldStruct) Binder() BinderT[TestStructEmbeddedFieldStruct] {

	this.TestStructEmbeddedFieldAnonymousPtr = &TestStructEmbeddedFieldAnonymousPtr{}

	return NewStructX(this, []Addressable{
		NewField(&this.AnonString, NewPrimitive[string](
			OptDefault[string]("default"),
			OptParameter[string](key.New("anonString")),
		)),

		NewField(&this.AnonBoolean, NewPrimitive[bool](
			OptDefault[bool](true),
			OptParameter[bool](key.New("anonBoolean")),
		)),

		NewField(&this.AnonStringPtr, NewPrimitive[string](
			OptDefault[string]("default ptr"),
			OptParameter[string](key.New("anonStringPtr")),
		)),

		NewField(&this.AnonBooleanPtr, NewPrimitive[bool](
			OptDefault[bool](true),

			OptParameter[bool](key.New("anonBooleanPtr")),
		)),
	}, OptConvertiblesRecursive[TestStructEmbeddedFieldStruct](conversion_type.Json()...))

}

type TestStructEmbeddedFieldAnonymous struct {
	AnonString  string `json:"anonString,omitempty"`
	AnonBoolean bool   `json:"anonBoolean,omitempty"`
}

type TestStructEmbeddedFieldAnonymousPtr struct {
	AnonStringPtr  string `json:"anonStringPtr,omitempty"`
	AnonBooleanPtr bool   `json:"anonBooleanPtr,omitempty"`
}

func TestStructEmbeddedField(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		setter      func() Binder
		error       error
		param       any
		paramTarget func() any
	}{
		{
			name: "success",
			setter: func() Binder {

				basic := &TestStructEmbeddedFieldStruct{}
				return basic.Binder()
			},
			paramTarget: func() any {

				return &TestStructEmbeddedFieldStruct{}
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
			setter: func() Binder {

				basic := &TestStructEmbeddedFieldStruct{}
				return basic.Binder()
			},
			paramTarget: func() any {

				return &TestStructEmbeddedFieldStruct{}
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

			binder := testCase.setter()
			Json, err := json.Marshal(testCase.param)
			assert.NoError(t, err)

			Container, err := container.NewJson(Json)
			assert.NoError(t, err)

			jsonStruct := testCase.paramTarget()
			err = json.Unmarshal(Json, jsonStruct)

			if testCase.error == nil {
				assert.NoError(t, err)
			}

			binderStruct := testCase.paramTarget()

			ok, err := binder.Set(binderStruct, Container)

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

func TestStructEmbeddedFieldDefault(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		setter func() (Binder, any)
		error  error
		expect any
	}{
		{
			name: "success",
			setter: func() (Binder, any) {

				return (&TestStructEmbeddedFieldStruct{}).Binder(), &TestStructEmbeddedFieldStruct{}
			},
			expect: &TestStructEmbeddedFieldStruct{
				TestStructEmbeddedFieldAnonymous: TestStructEmbeddedFieldAnonymous{
					AnonString:  "default",
					AnonBoolean: true,
				},
				TestStructEmbeddedFieldAnonymousPtr: &TestStructEmbeddedFieldAnonymousPtr{
					AnonStringPtr:  "default ptr",
					AnonBooleanPtr: true,
				},
			},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder, param := testCase.setter()
			ok, err := binder.SetDefault(param)

			if testCase.error != nil {

				assert.Equal(t, testCase.error, err)

			} else {

				assert.True(t, ok)
				assert.NoError(t, err)

				assert.Equal(t, param, testCase.expect)
			}

		})
	}
}

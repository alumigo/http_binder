package binder

import (
	"encoding/json"
	"testing"

	conversion_type "github.com/aeralia/conversion/type"
	"github.com/aeralia/http_binder/key"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

type TestStructEmbeddedStruct struct {
	TestStructEmbeddedAnonymous
	*TestStructEmbeddedAnonymousPtr
}

func (this *TestStructEmbeddedStruct) Binder() BinderT[TestStructEmbeddedStruct] {

	this.TestStructEmbeddedAnonymousPtr = &TestStructEmbeddedAnonymousPtr{}

	return NewStructX(this, []Addressable{

		NewField(&this.TestStructEmbeddedAnonymous, (&TestStructEmbeddedAnonymous{}).Binder(
			OptDefault[TestStructEmbeddedAnonymous](TestStructEmbeddedAnonymous{
				AnonString:  "default",
				AnonBoolean: true,
			}),
			OptParameter[TestStructEmbeddedAnonymous](key.New("testStructEmbeddedAnonymous")),
		)),

		NewField(&this.TestStructEmbeddedAnonymousPtr, Pointer((&TestStructEmbeddedAnonymousPtr{}).Binder(
			OptDefault[TestStructEmbeddedAnonymousPtr](TestStructEmbeddedAnonymousPtr{
				AnonStringPtr:  "default ptr",
				AnonBooleanPtr: true,
			}),
			OptParameter[TestStructEmbeddedAnonymousPtr](key.New("testStructEmbeddedAnonymousPtr")),
		))),
	}, OptConvertiblesRecursive[TestStructEmbeddedStruct](conversion_type.Json()...))

}

type TestStructEmbeddedAnonymous struct {
	AnonString  string `json:"anonString,omitempty"`
	AnonBoolean bool   `json:"anonBoolean,omitempty"`
}

func (this *TestStructEmbeddedAnonymous) Binder(opts ...Option[TestStructEmbeddedAnonymous]) BinderT[TestStructEmbeddedAnonymous] {

	return NewStructX(this, []Addressable{

		NewField(&this.AnonString, NewPrimitive[string](
			OptParameter[string](key.New("anonString")),
		)),

		NewField(&this.AnonBoolean, NewPrimitive[bool](
			OptParameter[bool](key.New("anonBoolean")),
		)),
	}, opts...)

}

type TestStructEmbeddedAnonymousPtr struct {
	AnonStringPtr  string `json:"anonStringPtr,omitempty"`
	AnonBooleanPtr bool   `json:"anonBooleanPtr,omitempty"`
}

func (this *TestStructEmbeddedAnonymousPtr) Binder(opts ...Option[TestStructEmbeddedAnonymousPtr]) BinderT[TestStructEmbeddedAnonymousPtr] {

	return NewStructX(this, []Addressable{

		NewField(&this.AnonStringPtr, NewPrimitive[string](
			OptParameter[string](key.New("anonStringPtr")),
		)),

		NewField(&this.AnonBooleanPtr, NewPrimitive[bool](
			OptParameter[bool](key.New("anonBooleanPtr")),
		)),
	}, opts...)

}

func TestStructEmbedded(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		setter func() (Binder, any)
		isSet  bool
		error  error
		param  any
		expect any
	}{
		{
			isSet: true,
			name:  "success",
			setter: func() (Binder, any) {

				return (&TestStructEmbeddedStruct{}).Binder(), &TestStructEmbeddedStruct{}
			},
			expect: &TestStructEmbeddedStruct{
				TestStructEmbeddedAnonymous: TestStructEmbeddedAnonymous{
					AnonString:  "anonString",
					AnonBoolean: true,
				},
				TestStructEmbeddedAnonymousPtr: &TestStructEmbeddedAnonymousPtr{
					AnonStringPtr:  "anonStringPtr",
					AnonBooleanPtr: true,
				},
			},
			param: map[string]any{
				"testStructEmbeddedAnonymous": map[string]any{
					"anonString":  "anonString",
					"anonBoolean": true,
				},
				"testStructEmbeddedAnonymousPtr": map[string]any{
					"anonStringPtr":  "anonStringPtr",
					"anonBooleanPtr": true,
				},
			},
		},
		{
			name: "empty",
			setter: func() (Binder, any) {

				return (&TestStructEmbeddedStruct{}).Binder(), &TestStructEmbeddedStruct{}

			},
			expect: &TestStructEmbeddedStruct{},
			param:  map[string]any{},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder, param := testCase.setter()
			Json, err := json.Marshal(testCase.param)
			assert.NoError(t, err)

			Container, err := container.NewJson(Json)
			assert.NoError(t, err)

			if testCase.error == nil {
				assert.NoError(t, err)
			}

			ok, err := binder.Set(param, Container)

			if testCase.error != nil {

				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, ok, testCase.isSet)
				assert.NoError(t, err)

				assert.Equal(t, param, testCase.expect)
			}

		})
	}
}

func TestStructEmbeddedDefault(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		setter func() (Binder, any)
		isSet  bool
		error  error
		expect any
	}{
		{
			isSet: true,
			name:  "success",
			setter: func() (Binder, any) {

				return (&TestStructEmbeddedStruct{}).Binder(), &TestStructEmbeddedStruct{}
			},
			expect: &TestStructEmbeddedStruct{
				TestStructEmbeddedAnonymous: TestStructEmbeddedAnonymous{
					AnonString:  "default",
					AnonBoolean: true,
				},
				TestStructEmbeddedAnonymousPtr: &TestStructEmbeddedAnonymousPtr{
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

				assert.Equal(t, ok, testCase.isSet)
				assert.NoError(t, err)

				assert.Equal(t, param, testCase.expect)
			}

		})
	}
}

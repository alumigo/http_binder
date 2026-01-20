package bind2

import (
	"encoding/json"
	"reflect"
	"testing"

	conversion_type "github.com/aeralia/conversion/type"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

var testBasic = func() []byte {

	result, err := json.Marshal(map[string]any{
		"string":         "str",
		"int":            1,
		"bool":           true,
		"uint64":         10,
		"anonString":     "anonString",
		"anonInt":        11,
		"anonBoolean":    true,
		"anonStringPtr":  "anonStringPtr",
		"anonIntPtr":     12,
		"anonBooleanPtr": true,
		"slice": []any{
			"str1",
			"str2",
			"str3",
			"str4",
			"str5",
			"str6",
			"str7",
			"str8",
			"str9",
			"str10",
		},
		"map": map[string]any{
			"A": 1,
			"B": 2,
			"C": 3,
			"D": 4,
			"E": 5,
			"F": 6,
			"G": 7,
			"H": 8,
			"I": 9,
			"J": 10,
		},
		"ptrSubReg": map[string]any{
			//"string": "ptrSubReg",
			"int": 1001,
			//"bool":   true,
		},
		"ptrSub": map[string]any{
			"string": "ptrSub",
			"int":    1002,
			"bool":   true,
		},
		"sub": map[string]any{
			"string": "sub",
			"int":    1003,
			"bool":   true,
		},
		"subReg": map[string]any{
			"string": "subReg",
			"int":    1004,
			"bool":   true,
		},
		"subs": []map[string]any{
			{
				"string": "subs 1",
				"int":    10,
				"bool":   true,
			},
			{
				"string": "subs 2",
				"int":    20,
				"bool":   true,
			},
		},
	})

	if err != nil {
		panic(err)
	}

	return result
}()

type StructTest struct {
	String string `json:"string"`
	StructAnonymouseTest
	*StructAnonymousePtrTest
	Int       *int                     `json:"int"`
	Uint64    *uint64                  `json:"uint64"`
	Bool      bool                     `json:"bool"`
	Slice     []string                 `json:"slice"`
	Map       map[string]int           `json:"map"`
	PtrSubReg *StructSubRegisteredTest `json:"ptrSubReg"`
	PtrSub    *StructSubTest           `json:"ptrSub"`
	SubReg    StructSubRegisteredTest  `json:"subReg"`
	Sub       StructSubTest            `json:"sub"`
	Subs      []StructSubTest          `json:"subs"`
}
type StructSubTest struct {
	//String string `json:"string"`
	Int int `json:"int"`
	//Bool   bool   `json:"bool"`
}

type StructAnonymouseTest struct {
	AnonString string `json:"anonString"`
	AnonInt    int    `json:"anonInt"`
	AnonBool   bool   `json:"anonBoolean"`
}
type StructAnonymousePtrTest struct {
	AnonStringPtr string `json:"anonStringPtr"`
	AnonIntPtr    int    `json:"anonIntPtr"`
	AnonBoolPtr   bool   `json:"anonBooleanPtr"`
}

type StructSubRegisteredTest struct {
	String string `json:"string"`
	Int    int    `json:"int"`
	Bool   bool   `json:"bool"`
}

func init() {

	RegisterFactory(NewStruct[StructTest])
	RegisterFactory(NewStruct[StructAnonymouseTest])
	RegisterFactory(NewPointer[StructAnonymouseTest])
	RegisterFactory(NewStruct[StructSubRegisteredTest])
	RegisterFactory(NewPointer[StructSubRegisteredTest])
	RegisterFactory(NewStruct[StructAnonymousePtrTest])
	RegisterFactory(NewPointer[StructAnonymousePtrTest])
	RegisterFactory(NewStruct[StructSubTest])
	RegisterFactory(NewPointer[StructSubTest])
	RegisterFactory(NewStruct[StructSubRegisteredTest])
	RegisterFactory(NewPointer[StructSubRegisteredTest])
	RegisterFactory(NewSliceT[StructSubRegisteredTest])
	RegisterFactory(NewSliceT[StructSubTest])
}

func TestStruct(t *testing.T) {
	t.Parallel()

	N, ok := node.NewStruct(reflect.TypeOf(StructTest{}))
	assert.Equal(t, ok, true)

	str, ok, err := NewStructReflect(N, []string{"json"})
	assert.NoError(t, err)
	assert.Equal(t, ok, true)

	str.AddConversionsNested(conversion_type.Json())

	reg := factories
	_ = reg
	src, _ := container.NewJson(testBasic)
	{
		instance := &StructTest{}
		ok, err = str.Set(instance, src)
		assert.NoError(t, err)
		assert.Equal(t, ok, true)

		instanceJson := &StructTest{}
		err = json.Unmarshal(testBasic, instanceJson)
		assert.NoError(t, err)
		assert.Equal(t, instanceJson, instance)
	}
	//{
	//	instance := &StructTest{}
	//	ok, err = str.Set(instance, src)
	//	assert.NoError(t, err)
	//	assert.Equal(t, ok, true)
	//
	//	instanceJson := &StructTest{}
	//	err = json.Unmarshal(testBasic, instanceJson)
	//	assert.NoError(t, err)
	//	assert.Equal(t, instanceJson, instance)
	//}

}

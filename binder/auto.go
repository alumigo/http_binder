package binder

import (
	"reflect"

	"github.com/alumigo/schema"
)

var factories []AutoFactory

type AutoFactory func(schema.Schema) (Bind, bool, error)

func init() {

	factories = []AutoFactory{

		NewAny,
		NewStructReflect,
		NewInterfaceReflect,
		NewArrayReflect,

		// primitive
		NewPrimitive[bool],
		NewPrimitive[int],
		NewPrimitive[int8],
		NewPrimitive[int16],
		NewPrimitive[int32],
		NewPrimitive[int64],
		NewPrimitive[uint],
		NewPrimitive[uint8],
		NewPrimitive[uint16],
		NewPrimitive[uint32],
		NewPrimitive[uint64],
		NewPrimitive[float32],
		NewPrimitive[float64],
		NewPrimitive[string],

		// pointer
		NewPointer[bool],
		NewPointer[int],
		NewPointer[int8],
		NewPointer[int16],
		NewPointer[int32],
		NewPointer[int64],
		NewPointer[uint],
		NewPointer[uint8],
		NewPointer[uint16],
		NewPointer[uint32],
		NewPointer[uint64],
		NewPointer[float32],
		NewPointer[float64],
		NewPointer[string],

		NewPointerReflect,

		// slice
		NewSlice[[]bool],
		NewSlice[[]int],
		NewSlice[[]int8],
		NewSlice[[]int16],
		NewSlice[[]int32],
		NewSlice[[]int64],
		NewSlice[[]uint],
		NewSlice[[]uint8],
		NewSlice[[]uint16],
		NewSlice[[]uint32],
		NewSlice[[]uint64],
		NewSlice[[]float32],
		NewSlice[[]float64],
		NewSlice[[]string],

		NewSliceReflect,

		// map[bool]x
		NewMap[map[bool]bool],
		NewMap[map[bool]int],
		NewMap[map[bool]int8],
		NewMap[map[bool]int16],
		NewMap[map[bool]int32],
		NewMap[map[bool]int64],
		NewMap[map[bool]uint],
		NewMap[map[bool]uint8],
		NewMap[map[bool]uint16],
		NewMap[map[bool]uint32],
		NewMap[map[bool]uint64],
		NewMap[map[bool]float32],
		NewMap[map[bool]float64],
		NewMap[map[bool]string],

		// map[int]x
		NewMap[map[int]bool],
		NewMap[map[int]int],
		NewMap[map[int]int8],
		NewMap[map[int]int16],
		NewMap[map[int]int32],
		NewMap[map[int]int64],
		NewMap[map[int]uint],
		NewMap[map[int]uint8],
		NewMap[map[int]uint16],
		NewMap[map[int]uint32],
		NewMap[map[int]uint64],
		NewMap[map[int]float32],
		NewMap[map[int]float64],
		NewMap[map[int]string],

		// map[int8]x
		NewMap[map[int8]bool],
		NewMap[map[int8]int],
		NewMap[map[int8]int8],
		NewMap[map[int8]int16],
		NewMap[map[int8]int32],
		NewMap[map[int8]int64],
		NewMap[map[int8]uint],
		NewMap[map[int8]uint8],
		NewMap[map[int8]uint16],
		NewMap[map[int8]uint32],
		NewMap[map[int8]uint64],
		NewMap[map[int8]float32],
		NewMap[map[int8]float64],
		NewMap[map[int8]string],

		// map[int16]x
		NewMap[map[int16]bool],
		NewMap[map[int16]int],
		NewMap[map[int16]int8],
		NewMap[map[int16]int16],
		NewMap[map[int16]int32],
		NewMap[map[int16]int64],
		NewMap[map[int16]uint],
		NewMap[map[int16]uint8],
		NewMap[map[int16]uint16],
		NewMap[map[int16]uint32],
		NewMap[map[int16]uint64],
		NewMap[map[int16]float32],
		NewMap[map[int16]float64],
		NewMap[map[int16]string],

		// map[int32]x
		NewMap[map[int32]bool],
		NewMap[map[int32]int],
		NewMap[map[int32]int8],
		NewMap[map[int32]int16],
		NewMap[map[int32]int32],
		NewMap[map[int32]int64],
		NewMap[map[int32]uint],
		NewMap[map[int32]uint8],
		NewMap[map[int32]uint16],
		NewMap[map[int32]uint32],
		NewMap[map[int32]uint64],
		NewMap[map[int32]float32],
		NewMap[map[int32]float64],
		NewMap[map[int32]string],

		// map[int64]x
		NewMap[map[int64]bool],
		NewMap[map[int64]int],
		NewMap[map[int64]int8],
		NewMap[map[int64]int16],
		NewMap[map[int64]int32],
		NewMap[map[int64]int64],
		NewMap[map[int64]uint],
		NewMap[map[int64]uint8],
		NewMap[map[int64]uint16],
		NewMap[map[int64]uint32],
		NewMap[map[int64]uint64],
		NewMap[map[int64]float32],
		NewMap[map[int64]float64],
		NewMap[map[int64]string],

		// map[int64]x
		NewMap[map[int64]bool],
		NewMap[map[int64]int],
		NewMap[map[int64]int8],
		NewMap[map[int64]int16],
		NewMap[map[int64]int32],
		NewMap[map[int64]int64],
		NewMap[map[int64]uint],
		NewMap[map[int64]uint8],
		NewMap[map[int64]uint16],
		NewMap[map[int64]uint32],
		NewMap[map[int64]uint64],
		NewMap[map[int64]float32],
		NewMap[map[int64]float64],
		NewMap[map[int64]string],

		// map[uint]x
		NewMap[map[uint]bool],
		NewMap[map[uint]int],
		NewMap[map[uint]int8],
		NewMap[map[uint]int16],
		NewMap[map[uint]int32],
		NewMap[map[uint]int64],
		NewMap[map[uint]uint],
		NewMap[map[uint]uint8],
		NewMap[map[uint]uint16],
		NewMap[map[uint]uint32],
		NewMap[map[uint]uint64],
		NewMap[map[uint]float32],
		NewMap[map[uint]float64],
		NewMap[map[uint]string],

		// map[uint8]x
		NewMap[map[uint8]bool],
		NewMap[map[uint8]int],
		NewMap[map[uint8]int8],
		NewMap[map[uint8]int16],
		NewMap[map[uint8]int32],
		NewMap[map[uint8]int64],
		NewMap[map[uint8]uint],
		NewMap[map[uint8]uint8],
		NewMap[map[uint8]uint16],
		NewMap[map[uint8]uint32],
		NewMap[map[uint8]uint64],
		NewMap[map[uint8]float32],
		NewMap[map[uint8]float64],
		NewMap[map[uint8]string],

		// map[uint16]x
		NewMap[map[uint16]bool],
		NewMap[map[uint16]int],
		NewMap[map[uint16]int8],
		NewMap[map[uint16]int16],
		NewMap[map[uint16]int32],
		NewMap[map[uint16]int64],
		NewMap[map[uint16]uint],
		NewMap[map[uint16]uint8],
		NewMap[map[uint16]uint16],
		NewMap[map[uint16]uint32],
		NewMap[map[uint16]uint64],
		NewMap[map[uint16]float32],
		NewMap[map[uint16]float64],
		NewMap[map[uint16]string],

		// map[uint32]x
		NewMap[map[uint32]bool],
		NewMap[map[uint32]int],
		NewMap[map[uint32]int8],
		NewMap[map[uint32]int16],
		NewMap[map[uint32]int32],
		NewMap[map[uint32]int64],
		NewMap[map[uint32]uint],
		NewMap[map[uint32]uint8],
		NewMap[map[uint32]uint16],
		NewMap[map[uint32]uint32],
		NewMap[map[uint32]uint64],
		NewMap[map[uint32]float32],
		NewMap[map[uint32]float64],
		NewMap[map[uint32]string],

		// map[uint64]x
		NewMap[map[uint64]bool],
		NewMap[map[uint64]int],
		NewMap[map[uint64]int8],
		NewMap[map[uint64]int16],
		NewMap[map[uint64]int32],
		NewMap[map[uint64]int64],
		NewMap[map[uint64]uint],
		NewMap[map[uint64]uint8],
		NewMap[map[uint64]uint16],
		NewMap[map[uint64]uint32],
		NewMap[map[uint64]uint64],
		NewMap[map[uint64]float32],
		NewMap[map[uint64]float64],
		NewMap[map[uint64]string],

		// map[float32]x
		NewMap[map[float32]bool],
		NewMap[map[float32]int],
		NewMap[map[float32]int8],
		NewMap[map[float32]int16],
		NewMap[map[float32]int32],
		NewMap[map[float32]int64],
		NewMap[map[float32]uint],
		NewMap[map[float32]uint8],
		NewMap[map[float32]uint16],
		NewMap[map[float32]uint32],
		NewMap[map[float32]uint64],
		NewMap[map[float32]float32],
		NewMap[map[float32]float64],
		NewMap[map[float32]string],

		// map[float64]x
		NewMap[map[float64]bool],
		NewMap[map[float64]int],
		NewMap[map[float64]int8],
		NewMap[map[float64]int16],
		NewMap[map[float64]int32],
		NewMap[map[float64]int64],
		NewMap[map[float64]uint],
		NewMap[map[float64]uint8],
		NewMap[map[float64]uint16],
		NewMap[map[float64]uint32],
		NewMap[map[float64]uint64],
		NewMap[map[float64]float32],
		NewMap[map[float64]float64],
		NewMap[map[float64]string],

		// map[string]x
		NewMap[map[string]bool],
		NewMap[map[string]int],
		NewMap[map[string]int8],
		NewMap[map[string]int16],
		NewMap[map[string]int32],
		NewMap[map[string]int64],
		NewMap[map[string]uint],
		NewMap[map[string]uint8],
		NewMap[map[string]uint16],
		NewMap[map[string]uint32],
		NewMap[map[string]uint64],
		NewMap[map[string]float32],
		NewMap[map[string]float64],
		NewMap[map[string]string],

		NewMapReflect,
	}

}

func RegisterFactory(factory ...AutoFactory) {

	factories = append(factory, factories...)
}

func Auto(n schema.Schema) (result Bind, ok bool, err error) {

	for _, val := range factories {

		result, ok, err = val(n)
		if err != nil {
			return
		}
		if ok {
			return
		}
	}

	return nil, false, err

}

func AutoFromReflectType(rt reflect.Type) (result Bind, ok bool, err error) {

	var n schema.Schema
	n, ok = schema.NewAuto(rt)
	if !ok {
		return nil, false, nil
	}

	return Auto(n)

}

func AutoWithOption(n schema.Schema, options ...schema.Option) (result Bind, ok bool, err error) {

	result, ok, err = Auto(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = result.Option(options...)
	return nil, err == nil, err

}

func AutoWithOptionRecursive(n schema.Schema, options ...schema.Option) (result Bind, ok bool, err error) {

	result, ok, err = Auto(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = result.OptionRecursive(options...)
	if err != nil {
		return nil, false, err
	}

	return result, true, nil
}

func AutoWithOptionFromReflection(rt reflect.Type, options ...schema.Option) (result Bind, ok bool, err error) {

	var n schema.Schema
	n, ok = schema.NewAuto(rt)
	if !ok {
		return nil, false, nil
	}

	result, ok, err = Auto(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = result.Option(options...)
	return nil, err == nil, err

}

func AutoWithOptionRecursiveFromReflection(rt reflect.Type, options ...schema.Option) (result Bind, ok bool, err error) {

	var n schema.Schema
	n, ok = schema.NewAuto(rt)
	if !ok {
		return nil, false, nil
	}

	result, ok, err = Auto(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = result.OptionRecursive(options...)
	if err != nil {
		return nil, false, err
	}

	return result, true, nil
}

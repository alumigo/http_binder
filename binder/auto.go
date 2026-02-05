package binder

import (
	"reflect"

	"github.com/aeralia/reflection/node"
)

var factories []AutoFactory

type AutoFactory func(node.Node /*, []Option*/) (Bind, bool, error)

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
		NewSlice[bool],
		NewSlice[int],
		NewSlice[int8],
		NewSlice[int16],
		NewSlice[int32],
		NewSlice[int64],
		NewSlice[uint],
		NewSlice[uint8],
		NewSlice[uint16],
		NewSlice[uint32],
		NewSlice[uint64],
		NewSlice[float32],
		NewSlice[float64],
		NewSlice[string],

		NewSliceReflect,

		// map[bool]x
		NewMap[bool, bool],
		NewMap[bool, int],
		NewMap[bool, int8],
		NewMap[bool, int16],
		NewMap[bool, int32],
		NewMap[bool, int64],
		NewMap[bool, uint],
		NewMap[bool, uint8],
		NewMap[bool, uint16],
		NewMap[bool, uint32],
		NewMap[bool, uint64],
		NewMap[bool, float32],
		NewMap[bool, float64],
		NewMap[bool, string],

		// map[int]x
		NewMap[int, bool],
		NewMap[int, int],
		NewMap[int, int8],
		NewMap[int, int16],
		NewMap[int, int32],
		NewMap[int, int64],
		NewMap[int, uint],
		NewMap[int, uint8],
		NewMap[int, uint16],
		NewMap[int, uint32],
		NewMap[int, uint64],
		NewMap[int, float32],
		NewMap[int, float64],
		NewMap[int, string],

		// map[int8]x
		NewMap[int8, bool],
		NewMap[int8, int],
		NewMap[int8, int8],
		NewMap[int8, int16],
		NewMap[int8, int32],
		NewMap[int8, int64],
		NewMap[int8, uint],
		NewMap[int8, uint8],
		NewMap[int8, uint16],
		NewMap[int8, uint32],
		NewMap[int8, uint64],
		NewMap[int8, float32],
		NewMap[int8, float64],
		NewMap[int8, string],

		// map[int16]x
		NewMap[int16, bool],
		NewMap[int16, int],
		NewMap[int16, int8],
		NewMap[int16, int16],
		NewMap[int16, int32],
		NewMap[int16, int64],
		NewMap[int16, uint],
		NewMap[int16, uint8],
		NewMap[int16, uint16],
		NewMap[int16, uint32],
		NewMap[int16, uint64],
		NewMap[int16, float32],
		NewMap[int16, float64],
		NewMap[int16, string],

		// map[int32]x
		NewMap[int32, bool],
		NewMap[int32, int],
		NewMap[int32, int8],
		NewMap[int32, int16],
		NewMap[int32, int32],
		NewMap[int32, int64],
		NewMap[int32, uint],
		NewMap[int32, uint8],
		NewMap[int32, uint16],
		NewMap[int32, uint32],
		NewMap[int32, uint64],
		NewMap[int32, float32],
		NewMap[int32, float64],
		NewMap[int32, string],

		// map[int64]x
		NewMap[int64, bool],
		NewMap[int64, int],
		NewMap[int64, int8],
		NewMap[int64, int16],
		NewMap[int64, int32],
		NewMap[int64, int64],
		NewMap[int64, uint],
		NewMap[int64, uint8],
		NewMap[int64, uint16],
		NewMap[int64, uint32],
		NewMap[int64, uint64],
		NewMap[int64, float32],
		NewMap[int64, float64],
		NewMap[int64, string],

		// map[int64]x
		NewMap[int64, bool],
		NewMap[int64, int],
		NewMap[int64, int8],
		NewMap[int64, int16],
		NewMap[int64, int32],
		NewMap[int64, int64],
		NewMap[int64, uint],
		NewMap[int64, uint8],
		NewMap[int64, uint16],
		NewMap[int64, uint32],
		NewMap[int64, uint64],
		NewMap[int64, float32],
		NewMap[int64, float64],
		NewMap[int64, string],

		// map[uint]x
		NewMap[uint, bool],
		NewMap[uint, int],
		NewMap[uint, int8],
		NewMap[uint, int16],
		NewMap[uint, int32],
		NewMap[uint, int64],
		NewMap[uint, uint],
		NewMap[uint, uint8],
		NewMap[uint, uint16],
		NewMap[uint, uint32],
		NewMap[uint, uint64],
		NewMap[uint, float32],
		NewMap[uint, float64],
		NewMap[uint, string],

		// map[uint8]x
		NewMap[uint8, bool],
		NewMap[uint8, int],
		NewMap[uint8, int8],
		NewMap[uint8, int16],
		NewMap[uint8, int32],
		NewMap[uint8, int64],
		NewMap[uint8, uint],
		NewMap[uint8, uint8],
		NewMap[uint8, uint16],
		NewMap[uint8, uint32],
		NewMap[uint8, uint64],
		NewMap[uint8, float32],
		NewMap[uint8, float64],
		NewMap[uint8, string],

		// map[uint16]x
		NewMap[uint16, bool],
		NewMap[uint16, int],
		NewMap[uint16, int8],
		NewMap[uint16, int16],
		NewMap[uint16, int32],
		NewMap[uint16, int64],
		NewMap[uint16, uint],
		NewMap[uint16, uint8],
		NewMap[uint16, uint16],
		NewMap[uint16, uint32],
		NewMap[uint16, uint64],
		NewMap[uint16, float32],
		NewMap[uint16, float64],
		NewMap[uint16, string],

		// map[uint32]x
		NewMap[uint32, bool],
		NewMap[uint32, int],
		NewMap[uint32, int8],
		NewMap[uint32, int16],
		NewMap[uint32, int32],
		NewMap[uint32, int64],
		NewMap[uint32, uint],
		NewMap[uint32, uint8],
		NewMap[uint32, uint16],
		NewMap[uint32, uint32],
		NewMap[uint32, uint64],
		NewMap[uint32, float32],
		NewMap[uint32, float64],
		NewMap[uint32, string],

		// map[uint64]x
		NewMap[uint64, bool],
		NewMap[uint64, int],
		NewMap[uint64, int8],
		NewMap[uint64, int16],
		NewMap[uint64, int32],
		NewMap[uint64, int64],
		NewMap[uint64, uint],
		NewMap[uint64, uint8],
		NewMap[uint64, uint16],
		NewMap[uint64, uint32],
		NewMap[uint64, uint64],
		NewMap[uint64, float32],
		NewMap[uint64, float64],
		NewMap[uint64, string],

		// map[float32]x
		NewMap[float32, bool],
		NewMap[float32, int],
		NewMap[float32, int8],
		NewMap[float32, int16],
		NewMap[float32, int32],
		NewMap[float32, int64],
		NewMap[float32, uint],
		NewMap[float32, uint8],
		NewMap[float32, uint16],
		NewMap[float32, uint32],
		NewMap[float32, uint64],
		NewMap[float32, float32],
		NewMap[float32, float64],
		NewMap[float32, string],

		// map[float64]x
		NewMap[float64, bool],
		NewMap[float64, int],
		NewMap[float64, int8],
		NewMap[float64, int16],
		NewMap[float64, int32],
		NewMap[float64, int64],
		NewMap[float64, uint],
		NewMap[float64, uint8],
		NewMap[float64, uint16],
		NewMap[float64, uint32],
		NewMap[float64, uint64],
		NewMap[float64, float32],
		NewMap[float64, float64],
		NewMap[float64, string],

		// map[string]x
		NewMap[string, bool],
		NewMap[string, int],
		NewMap[string, int8],
		NewMap[string, int16],
		NewMap[string, int32],
		NewMap[string, int64],
		NewMap[string, uint],
		NewMap[string, uint8],
		NewMap[string, uint16],
		NewMap[string, uint32],
		NewMap[string, uint64],
		NewMap[string, float32],
		NewMap[string, float64],
		NewMap[string, string],

		NewMapReflect,
	}

}

func RegisterFactory(factory ...AutoFactory) {

	factories = append(factory, factories...)
}

func Auto(n node.Node) (result Bind, ok bool, err error) {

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

func AutoWithOption(n node.Node, options ...Option) (result Bind, ok bool, err error) {

	result, ok, err = Auto(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = result.ApplyOption(options...)
	return nil, err == nil, err

}

func AutoWithOptionRecursive(n node.Node, options ...Option) (result Bind, ok bool, err error) {

	result, ok, err = Auto(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = result.ApplyOptionsRecursively(options...)
	if err != nil {
		return nil, false, err
	}

	return result, true, nil
}

func AutoWithOptionFromReflection(rt reflect.Type, options ...Option) (result Bind, ok bool, err error) {

	var n node.Node
	n, ok = node.NewAuto(rt)
	if !ok {
		return nil, false, nil
	}

	result, ok, err = Auto(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = result.ApplyOption(options...)
	return nil, err == nil, err

}

func AutoWithOptionRecursiveFromReflection(rt reflect.Type, options ...Option) (result Bind, ok bool, err error) {

	var n node.Node
	n, ok = node.NewAuto(rt)
	if !ok {
		return nil, false, nil
	}

	result, ok, err = Auto(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = result.ApplyOptionsRecursively(options...)
	if err != nil {
		return nil, false, err
	}

	return result, true, nil
}

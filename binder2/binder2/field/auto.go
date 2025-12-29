package field

import (
	"reflect"
)

//func FieldFactory[Type Field](fn func(field reflect.StructField) []Type) func(reflect.StructField) []Field {
//
//	return func(field reflect.StructField) []Field {
//
//		return fn(field)
//	}
//}

func Auto[A any](
	Struct reflect.Type,
	// k key.Keys,
	// schema Setter,
	// address map[unsafe.Pointer]Addressable,
) (result []Field[A]) {

	factories := []func(reflect.StructField) []Field[A]{
		NewDirect[A],

		NewEmbedded[A],
		NewEmbeddedField[A],

		NewEmbeddedPtr[A],
		NewEmbeddedPtrField[A],
	}

	return AutoFactory(Struct, factories)
}

func AutoFactory[A any](
	Struct reflect.Type,
	factories []func(reflect.StructField) []Field[A],
) (result []Field[A]) {

	numField := Struct.NumField()

	for i := 0; i < numField; i++ {

		field := Struct.Field(i)

		for _, f := range factories {

			fields := f(field)
			//if len(fields) > 0 {
			result = append(result, fields...)
			//break
			//}

		}

	}

	return result
}

//func FieldAutoField[A any](
//	Struct reflect.Type,
//) (result []Field[A]) {
//
//	factories := []func(reflect.StructField) []Field[A]{
//		NewDirect[A],
//
//		//NewEmbedded[A],
//		NewEmbeddedField[A],
//
//		//NewEmbeddedPtr[A],
//		NewEmbeddedPtrField[A],
//	}
//
//	return AutoFactory(Struct, factories)
//}

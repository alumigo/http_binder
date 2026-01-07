package field

import (
	"reflect"
)

func Auto[A any](
	Struct reflect.Type,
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
			result = append(result, fields...)

		}

	}

	return result
}

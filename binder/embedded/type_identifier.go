package embedded

import (
	"fmt"
	"reflect"
	"unsafe"
)

func TypeIdentifier(reflectType reflect.Type, address unsafe.Pointer) string {

	return fmt.Sprintf("%p:%s", address, reflectType.String())
}

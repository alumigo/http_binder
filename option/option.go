package option

import (
	"github.com/aeralia/value/container"
)

type Param[T any] struct {
	Source container.Getter
	Raw    Value[any]
	Data   Value[T]
}
type Value[T any] struct {
	Value T
	IsSet bool
}

//type Option[T any] interface {
//	Flatten() []Option[T]
//}

//type Conversion[T any] interface {
//	Option[T]
//	conversion.Conversion[T]
//}

//type Conversion[T any] interface {
//	Option[T]
//	conversion.Conversion[T]
//}

//type Initialize[T any] interface {
//	Option[T]
//	Initialize(data *Param[T])
//}
//
//type BeforeSet[T any] interface {
//	Option[T]
//	BeforeSet(data *Param[T]) error
//}
//
//type AfterSet[T any] interface {
//	Option[T]
//	AfterSet(data *Param[T]) error
//}

// -----------

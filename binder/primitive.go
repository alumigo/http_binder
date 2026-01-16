package binder

import (
	"github.com/aeralia/number/number"
)

type Primitive[Field number.Number | bool | string | rune] struct {
	ComposeConversion[Field]
	ComposeValidator[Field]
	ComposeDefault[Field]
	ComposeKey[Field]
}

func NewPrimitive[Field number.Number | bool | string | rune](
	opts ...Option[Field],
) BinderT[Field] {
	return NewAny[Field](opts...)

}

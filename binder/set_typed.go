package binder

import (
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/value/container"
)

func SetTyped[T any](
	this interface {
		SetT(*T, container.Getter) (bool, error)
	},
	target any,
	source container.Getter,
) (bool, error) {

	binderT, ok := target.(*T)
	if !ok {
		var v T
		return false, errors2.NewTypeFromValue(v, target, nil)
	}

	return this.SetT(binderT, source)
}

package binder

import (
	errors2 "github.com/aeralia/errors/errors"
)

func SetDefaultTyped[T any](
	this interface {
		SetDefaultT(*T) (bool, error)
	},
	target any,
) (bool, error) {

	binderT, ok := target.(*T)
	if !ok {
		var v T
		return false, errors2.NewTypeFromValue(v, target, nil)
	}

	return this.SetDefaultT(binderT)
}

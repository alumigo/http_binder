package binder

import (
	"github.com/aeralia/value/value"
	"github.com/gookit/goutil/arrutil"
)

type BinderSources []BinderSource

func (receiver BinderSources) ForType(Type Source) (BinderSource, bool) {

	result := arrutil.Map(receiver, func(input BinderSource) (BinderSource, bool) {
		return input.ForType(Type)
	})

	return BinderSources(result), len(result) > 0
}

func (receiver BinderSources) IsReceiving(Type Source) bool {

	for _, binder := range receiver {
		if binder.IsReceiving(Type) {
			return true
		}
	}
	return false
}

func (receiver BinderSources) Get(v value.KeyValueGetter, suffix ...string) (value.Getter, error) {

	for _, binder := range receiver {

		val := binder.Get(v, suffix...)
		if val.Valid() {
			return val
		}
		_, ok := val.(error)
		if ok {
			return val
		}
	}

	return value.NewInvalid()
}

package binder

import (
	"github.com/aeralia/value/value"
)

type StdBinderSource struct {
	Source Source
	Keys   []string
	//Method bool
}

func (this StdBinderSource) ForType(Type Source) (BinderSource, bool) {

	return this, this.IsReceiving(Type)

}

func (this StdBinderSource) IsReceiving(src Source) bool {

	return this.Source.IsReceiving(src)
}

func (this StdBinderSource) Get(keyValue value.KeyValueGetter, suffix ...string) value.Getter {

	hasKey := len(this.Keys) > 0
	hasSuffix := len(suffix) > 0

	if hasKey && hasSuffix {

		keys := make([]string, 0, len(this.Keys)+len(suffix))
		keys = append(keys, this.Keys...)
		keys = append(keys, suffix...)

		return value.UtilGets(keyValue, keys)
	}

	if hasKey {

		return value.UtilGets(keyValue, this.Keys)

	}

	if hasSuffix {

		return value.UtilGets(keyValue, suffix)

	}

	return keyValue
}

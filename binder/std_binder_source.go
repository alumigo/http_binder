package binder

import (
	"github.com/aeralia/value/value"
)

type StdBinderSource struct {
	Source Source
	Keys   []string
	Method bool
}

func (this StdBinderSource) ForType(Type Source) (BinderSource, bool) {

	return this, this.IsReceiving(Type)

}

func (this StdBinderSource) IsReceiving(src Source) bool {

	return this.Source.IsReceiving(src)
}

func (this StdBinderSource) Get(keyValue value.KeyValueGetter) value.Getter {

	return value.UtilGets(keyValue, this.Keys)
}

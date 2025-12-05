package source

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/value/container"
)

type KeyValue struct {
	source Type
	keys   []any
}

func NewKeyValue(source Type, keys []any) *KeyValue {
	return &KeyValue{
		source: source,
		keys:   keys,
	}
}

//func (this *KeyValue) Total() (result uint32) {
//
//	return 1
//}

func (this *KeyValue) ForType(T Type) ([]Source, bool) {

	if this.source.IsReceiving(T) {

		return []Source{this}, true
	}

	return nil, false
}

func (this *KeyValue) Get(con container.Getter, suffix []any) (container.Getter, bool, error) {

	keyValue, ok := con.(container.KeyValueGetter)
	if !ok {
		return nil, false, errors.NewTypeFromValue(keyValue, con, nil)
	}

	hasKey := len(this.keys) > 0
	hasSuffix := len(suffix) > 0

	if hasKey && hasSuffix {

		keys := make([]any, 0, len(this.keys)+len(suffix))
		keys = append(keys, this.keys...)
		keys = append(keys, suffix...)

		return container.GetPaths(keyValue, keys...)
		//if !ok {
		//	panic("keys not exist")
		//}
		//return result, err
		//return value.UtilGets(keyValue, keys)
	}

	if hasKey {

		return container.GetPaths(keyValue, this.keys...)
		//if !ok {
		//	panic("keys not exist")
		//}
		//return result, err
		//return value.UtilGets(keyValue, this.Keys)

	}

	if hasSuffix {

		return container.GetPaths(keyValue, suffix...)
		//if !ok {
		//	panic("keys not exist")
		//}
		//return result, err
		//return value.UtilGets(keyValue, suffix)

	}

	return keyValue, true, nil
}

package key

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/binder2/parameter"
	"github.com/aeralia/value/container"
)

type Std struct {
	keys []any
}

func New(keys ...any) *Std {
	return &Std{
		keys,
	}
}

func (this *Std) ForParameter(Type parameter.Parameter) ([]Key, bool) {

	return []Key{this}, true
}

func (this *Std) Get(con container.Getter, suffix []any) (*Result, bool, error) {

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

		value, ok2, err := container.GetPaths(keyValue, keys...)
		return &Result{
			Key:   keys,
			Value: value,
		}, ok2, err
		//if !ok {
		//	panic("keys not exist")
		//}
		//return result, err
		//return value.UtilGets(keyValue, keys)
	}

	if hasKey {

		//return container.GetPaths(keyValue, this.keys...)
		value, ok2, err := container.GetPaths(keyValue, this.keys...)
		return &Result{
			Key:   this.keys,
			Value: value,
		}, ok2, err
		//if !ok {
		//	panic("keys not exist")
		//}
		//return result, err
		//return value.UtilGets(keyValue, this.Keys)

	}

	if hasSuffix {

		value, ok2, err := container.GetPaths(keyValue, suffix...)
		return &Result{
			Key:   suffix,
			Value: value,
		}, ok2, err
		//if !ok {
		//	panic("keys not exist")
		//}
		//return result, err
		//return value.UtilGets(keyValue, suffix)

	}

	return &Result{
		Key:   nil,
		Value: keyValue,
	}, true, nil

	//return keyValue, true, nil
}

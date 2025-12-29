package key

import (
	"github.com/aeralia/http_binder/binder2/parameter"
	"github.com/aeralia/value/container"
)

type Keys []Key

func (this Keys) ForParameter(T parameter.Parameter) ([]Key, bool) {

	results := make(Keys, 0, len(this))

	for _, source := range this {

		result, ok := source.ForParameter(T)
		if ok {
			results = append(results, result...)
		}
	}

	return results, len(results) > 0
}

//func (this *Std) GetKeyValue(con container.Getter, suffix []any) (container.Getter, bool, error) {
//
//	result, ok, err := this.GetKeyValue(con, suffix)
//	if !ok || err != nil {
//		return nil, ok, err
//	}
//
//	var keyValue container.KeyValueGetter
//	keyValue, ok = result.(container.KeyValueGetter)
//	if !ok {
//		return nil, false, errors.NewTypeFromValue(keyValue, con, nil)
//	}
//
//	return keyValue, true, nil
//}

func (this Keys) Get(v container.Getter, suffix []any) (data *Result, ok bool, err error) {

	if len(this) == 0 {

		if len(suffix) > 0 {

			return New(suffix...).Get(v, nil)
		}

		return &Result{
			Key:   nil,
			Value: v,
		}, !v.IsEmpty(), nil
	}

	for _, src := range this {

		data, ok, err = src.Get(v, suffix)
		if err != nil {
			return
		}
		if ok {
			return data, ok, nil
		}
	}

	return
}

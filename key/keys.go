package key

import (
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

type Keys []Key

func (this Keys) ForParameter(T parameter.Parameter) (Keys, bool) {

	results := lo.Filter(this, func(item Key, _ int) bool {
		return item.ForParameter(T)
	})

	return results, len(results) > 0
}

// func (this *Std) GetKeyValue(con container.Getter, suffix []any) (container.Getter, bool, error) {
//
//		result, ok, err := this.GetKeyValue(con, suffix)
//		if !ok || err != nil {
//			return nil, ok, err
//		}
//
//		var keyValue container.KeyValueGetter
//		keyValue, ok = result.(container.KeyValueGetter)
//		if !ok {
//			return nil, false, errors.NewTypeFromValue(keyValue, con, nil)
//		}
//
//		return keyValue, true, nil
//	}
func (this Keys) Get(v container.Getter /*, suffix []any*/) (data container.Getter, key Key, ok bool, err error) {

	if len(this) == 0 {

		//if len(suffix) > 0 {
		//
		//	return New(suffix...).Get(v, nil)
		//}

		return v, New(), !v.IsEmpty(), nil
	}

	for _, src := range this {

		data, ok, err = src.Get(v /*, suffix*/)
		if err != nil {
			return
		}
		if ok {
			return data, src, ok, nil
		}
	}

	return
}

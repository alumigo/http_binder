package source

import "github.com/aeralia/value/container"

type Sources []Source

func (this Sources) ForType(T Type) ([]Source, bool) {

	results := make(Sources, 0, len(this))

	for _, source := range this {

		result, ok := source.ForType(T)
		if ok {
			results = append(results, result...)
		}
	}

	return results, len(results) > 0
}

//func (this Sources) Total() (result uint32) {
//
//	for _, source := range this {
//
//		result = result + source.Total()
//
//	}
//
//	return result
//}

func (this Sources) Get(v container.Getter, suffix []any) (data container.Getter, ok bool, err error) {

	//if len(this) == 0 {
	//
	//	if len(suffix) > 0 {
	//		return NewKeyValue(SourceBody, nil).Get(v, suffix)
	//	}
	//
	//	return v, !v.IsEmpty(), nil
	//}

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

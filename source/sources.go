package source

import "github.com/aeralia/value/container"

type Sources []Source

func (this Sources) GetValue(v container.Getter, suffix ...any) (data container.Getter, ok bool, err error) {

	if len(this) == 0 {

		if len(suffix) > 0 {
			return NewKeyValue(SourceBody, nil).Get(v, suffix...)
		}

		return v, !v.IsEmpty(), nil
	}

	for _, src := range this {

		data, ok, err = src.Get(v, suffix...)
		if err != nil {
			return
		}
		if ok {
			return data, ok, nil
		}
	}

	return
}

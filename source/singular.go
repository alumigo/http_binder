package source

import (
	"github.com/aeralia/value/container"
)

type Singular struct {
	source Source
}

func NewSource(source Source) *Singular {

	return &Singular{
		source: source,
	}
}

func (this Singular) ForType(Type Source) (BinderSource, bool) {

	return this, this.IsReceiving(Type)

}

func (this Singular) Source() Source {

	return this.source
}

func (this Singular) IsReceiving(src Source) bool {

	return this.source.IsReceiving(src)
}

func (this Singular) Get(singular container.Getter, suffix ...any) (container.Getter, bool, error) {

	return singular, true, nil
}

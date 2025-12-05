package source

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/value/container"
)

type Passthru struct {
	source Type
}

func NewPassthru(
	source Type,
) *Passthru {
	return &Passthru{
		source: source,
	}
}

func (this *Passthru) ForType(T Type) ([]Source, bool) {

	return []Source{this}, false
}

func (this *Passthru) Get(con container.Getter, suffix []any) (container.Getter, bool, error) {

	passthru, ok := con.(container.KeyValueGetter)
	if !ok {
		return nil, false, errors.NewTypeFromValue(passthru, con, nil)
	}

	if len(suffix) > 0 {

		return container.GetPaths(passthru, suffix...)

	}

	return passthru, true, nil
}

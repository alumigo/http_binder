package source

import (
	"github.com/samber/lo"
)

func Body[K comparable](key ...K) *KeyValue {

	return NewKeyValue(
		SourceBody,
		lo.ToAnySlice(key),
	)
}

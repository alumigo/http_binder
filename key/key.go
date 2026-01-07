package key

import (
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
)

type Key interface {
	ForParameter(Type parameter.Parameter) bool
	Get(src container.Getter /*, suffix []any*/) (container.Getter, bool, error)
	Keys() []any
	WrapError(error) error
}

//type Result struct {
//	Key   []any
//	Value container.Getter
//}

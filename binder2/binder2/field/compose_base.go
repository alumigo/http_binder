package field

import (
	"github.com/aeralia/http_binder/binder2/key"
)

type ComposeBase struct {
	key key.Keys
	Setter
}

func NewComposeBase(
	setter Setter,
	key key.Keys,
) ComposeBase {

	return ComposeBase{
		key:    key,
		Setter: setter,
	}
}

//	func (f *ComposeBase[T]) SetKey(key []key.Key) {
//		f.key = key
//	}

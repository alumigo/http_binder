package bindable

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/option"
)

type Bindable interface {
	BinderOption() []option.Option
	Binder() []binder.Binder
}

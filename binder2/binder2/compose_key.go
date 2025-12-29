package binder2

import (
	"slices"

	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/http_binder/binder2/parameter"
	"github.com/aeralia/value/container"
)

type ComposeKey /*[Return any]*/ struct {
	key key.Keys
	//returns Return
}

func (this *ComposeKey /*[Return]*/) ForParameter(param parameter.Parameter) (*ComposeKey /*[Return]*/, bool) {

	result, ok := this.key.ForParameter(param)
	if !ok {
		return nil, false
	}

	self := *this
	self.key = result

	return &self, true
}

//func (this *ComposeKey[Return]) Validator(options ...func(OptionKey)) Return {
//
//	for _, option := range options {
//		option(this)
//	}
//	return this.returns
//}

func (this *ComposeKey /*[Return]*/) AddKey(keys ...key.Key) /*Return */ {

	this.key = slices.Clip(append(this.key, keys...))
	//return this.returns
}

func (this *ComposeKey /*[Return]*/) GetKey() []key.Key {

	return this.key
}

func (this *ComposeKey /*[Return]*/) GetValue(v container.Getter, suffix []any) (data *key.Result, ok bool, err error) {

	return this.key.Get(v, suffix)
}

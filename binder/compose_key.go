package binder

import (
	"slices"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/key"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/value/container"
)

type ComposeKey[Type any] struct {
	key key.Keys
}

func (this *ComposeKey[Type]) SetKey(keys []key.Key) {

	this.key = slices.Clip(keys)
}

func (this *ComposeKey[Type]) GetKey() []key.Key {

	return this.key
}

func (this *ComposeKey[Type]) ModifyKey(modifier func([]key.Key) []key.Key) {

	this.SetKey(modifier(this.GetKey()))
}

func (this *ComposeKey[Type]) ForParameter(T parameter.Parameter) (result ComposeKey[Type], ok bool) {

	var keys key.Keys
	keys, ok = this.key.ForParameter(T)
	if !ok {
		return
	}

	return ComposeKey[Type]{
		key: keys,
	}, true
}

//func (this *ComposeKey[Type]) Get(source container.Getter) (container.Getter, key.Key, bool, error) {
//
//	if len(this.key) == 0 {
//
//		return source, key.Nil, true, nil
//	}
//
//	for _, k := range this.key {
//
//		result, ok, err := k.Get(source)
//		if ok || err != nil {
//			return result, k, ok, errors.NewWithKeySkipEmpty(k.Keys(), err)
//		}
//	}
//
//	return nil, nil, false, nil
//}

func (this *ComposeKey[Type]) SetTo(
	target *Type,
	source container.Getter,
	handler func(*Type, container.Getter) (bool, error),
) (ok bool, err error) {

	if len(this.key) == 0 {

		return handler(target, source)
	}

	//var k key.Key
	for _, k := range this.key {

		var result container.Getter
		result, ok, err = k.Get(source)
		if err != nil {
			return ok, errors.NewWithKeySkipEmpty(k.Keys(), err)
		}
		if ok {
			ok, err = handler(target, result)
			if err != nil {

				return ok, errors.NewWithKeySkipEmpty(k.Keys(), err)
			}

			return ok, nil
		}
	}

	return
}

package source

//
//import (
//	"github.com/aeralia/http_binder/option"
//	"github.com/aeralia/value/container"
//)
//
//type Singular struct {
//	source option.Type
//}
//
//func NewSource(source option.Type) *Singular {
//
//	return &Singular{
//		source: source,
//	}
//}
//
//func (this Singular) TypedForParameter(Type option.Type) (BinderSource, bool) {
//
//	return this, this.IsReceiving(Type)
//
//}
//
//func (this Singular) Type() option.Type {
//
//	return this.source
//}
//
//func (this Singular) IsReceiving(src option.Type) bool {
//
//	return this.source.IsReceiving(src)
//}
//
//func (this Singular) Get(singular container.Getter, suffix ...any) (container.Getter, bool, error) {
//
//	return singular, true, nil
//}

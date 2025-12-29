package source

type Type string

const SourceEnvironment = "environment"

const SourceMethod Type = "method"
const SourcePath Type = "path"

const SourceHeader Type = "header"
const SourceQuery Type = "query"
const SourceBody Type = "body"

func (receiver Type) IsReceiving(src Type) bool {

	return receiver == src
}

var Types = []Type{
	SourceMethod,
	SourcePath,
	SourceHeader,
	SourceQuery,
	SourceBody,
}

//type BinderSource interface {
//	IsReceiving(Type Type) bool
//	TypedForParameter(Type Type) (BinderSource, bool)
//	Type() Type
//	Get(src container.Getter, suffix ...any) (container.Getter, bool, error)
//}

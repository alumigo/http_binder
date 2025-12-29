package parameter

type Parameter string

//const SourceEnvironment = "environment"
//
//const SourceMethod Parameter = "method"
//const SourcePath Parameter = "path"
//
//const SourceHeader Parameter = "header"
//const SourceQuery Parameter = "query"
//const SourceBody Parameter = "body"

func (receiver Parameter) IsReceiving(src Parameter) bool {

	return receiver == src
}

//var Types = []Parameter{
//	SourceMethod,
//	SourcePath,
//	SourceHeader,
//	SourceQuery,
//	SourceBody,
//}

//type BinderSource interface {
//	IsReceiving(Parameter Parameter) bool
//	TypedForParameter(Parameter Parameter) (BinderSource, bool)
//	Parameter() Parameter
//	Get(src container.Getter, suffix ...any) (container.Getter, bool, error)
//}

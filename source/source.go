package source

import "github.com/aeralia/value/container"

type Source string

const SourceMethod Source = "method"
const SourcePath Source = "path"
const SourceHeader Source = "header"
const SourceQuery Source = "query"
const SourceBody Source = "body"

func (receiver Source) IsReceiving(src Source) bool {

	return receiver == src
}

var Sources = []Source{
	SourceMethod,
	SourcePath,
	SourceHeader,
	SourceQuery,
	SourceBody,
}

type BinderSource interface {
	IsReceiving(Type Source) bool
	ForType(Type Source) (BinderSource, bool)
	Source() Source
	Get(src container.Getter, suffix ...any) (container.Getter, bool, error)
}

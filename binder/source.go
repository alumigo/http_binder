package binder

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

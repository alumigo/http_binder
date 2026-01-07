package parameter

type Parameter string

const Environment Parameter = "environment"
const Method Parameter = "method"
const Path Parameter = "path"
const Header Parameter = "header"
const Query Parameter = "query"
const Body Parameter = "body"

func (receiver Parameter) IsReceiving(src Parameter) bool {

	return receiver == src
}

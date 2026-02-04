package parameter

type Parameter = string

const Env Parameter = "env"
const Environment Parameter = "environment"
const Method Parameter = "method"
const Path Parameter = "path"
const Header Parameter = "header"
const Query Parameter = "query"
const Body Parameter = "body"

//func (receiver Parameter) IsReceiving(src Parameter) bool {
//
//	return receiver == src
//}

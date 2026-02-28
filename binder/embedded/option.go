package embedded

import (
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/embedded"
)

func Option(node node.Node) error {

	return embedded.OptionType(OptionFactory)(node)
}

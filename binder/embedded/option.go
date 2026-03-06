package embedded

import (
	"github.com/aeralia/value/node"
	"github.com/aeralia/value/node/embedded"
)

func Option(node node.Node) error {

	return embedded.OptionType(OptionFactory)(node)
}

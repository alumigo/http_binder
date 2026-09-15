package embedded

import (
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
)

func Option(node schema.Node) error {

	return embedded.OptionType(OptionFactory)(node)
}

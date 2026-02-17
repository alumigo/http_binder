package addressable

import (
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/addressable"
)

type Option interface {
	addressable.Addressable
	Apply(bind node.Node) error
}

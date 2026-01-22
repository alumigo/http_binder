package bind2

import (
	"github.com/samber/lo"
)

type Option func(Bind, *lo.Entry[int, Field]) error

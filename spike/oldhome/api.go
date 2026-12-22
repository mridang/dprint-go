// Package oldhome is a fixture for symbols that move to another package.
package oldhome

import "github.com/mridang/dprint-go/spike/newhome"

// MovedAliased moves to another package and leaves an alias behind.
type MovedAliased = newhome.MovedAliased

// Stay stays.
func Stay() {}

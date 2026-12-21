// Package oldhome is a fixture for symbols that move to another package.
package oldhome

// Moved moves to another package.
type Moved struct{}

// MovedFunc moves to another package.
func MovedFunc() {}

// MovedAliased moves to another package and leaves an alias behind.
type MovedAliased struct{}

// Stay stays.
func Stay() {}

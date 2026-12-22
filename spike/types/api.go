// Package types is a fixture for aliases and defined types.
package types

// AliasRemoved is removed.
type AliasRemoved = int

// AliasTarget changes its target.
type AliasTarget = int

// AliasToDefined becomes a defined type.
type AliasToDefined = int

// DefinedRemoved is removed.
type DefinedRemoved int

// DefinedUnderlying changes its underlying type.
type DefinedUnderlying int

// DefinedToAlias becomes an alias.
type DefinedToAlias int

// StructToInterface changes from a struct to an interface.
type StructToInterface struct{}

// FuncType changes its signature.
type FuncType func(a int) int

// DefinedWidened has a changed doc comment.
type DefinedWidened int

// NewAlias is new.
type NewAlias = int

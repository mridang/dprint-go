// Package types is a fixture for aliases and defined types.
package types

// AliasTarget changes its target.
type AliasTarget = int

// AliasToDefined becomes a defined type.
type AliasToDefined = int

// DefinedUnderlying changes its underlying type.
type DefinedUnderlying int

// DefinedToAlias becomes an alias.
type DefinedToAlias int

// StructToInterface changes from a struct to an interface.
type StructToInterface struct{}

// FuncType changes its signature.
type FuncType func(a int) int

// DefinedWidened gains nothing.
type DefinedWidened int

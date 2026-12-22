// Package types is a fixture for aliases and defined types.
package types

// AliasRemoved is removed.
type AliasRemoved = int

// AliasTarget changes its target.
type AliasTarget = string

// AliasToDefined becomes a defined type.
type AliasToDefined int

// DefinedRemoved is removed.
type DefinedRemoved int

// DefinedUnderlying changes its underlying type.
type DefinedUnderlying string

// DefinedToAlias becomes an alias.
type DefinedToAlias = int

// StructToInterface changes from a struct to an interface.
type StructToInterface interface{}

// FuncType changes its signature.
type FuncType func(a string) int

// DefinedWidened gains nothing.
type DefinedWidened int

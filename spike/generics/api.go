// Package generics is a fixture for type parameters and constraints.
package generics

// Number is a constraint that changes.
type Number interface {
	~int | ~string
}

// RemoveTypeParam loses a type parameter.
func RemoveTypeParam[T any, U any](a T, b U) {}

// AddTypeParam gains a type parameter.
func AddTypeParam[T any](a T) {}

// Tighten requires a stricter constraint.
func Tighten[T any](a T) {}

// Loosen requires a looser constraint.
func Loosen[T any](a T) {}

// Narrow drops a type from the type set.
func Narrow[T ~int | ~string](a T) {}

// Widen adds a type to the type set.
func Widen[T ~int | ~string](a T) {}

// Removed is removed.
func Removed[T any]() {}

// Box has a type parameter whose constraint changes.
type Box[T any] struct {
	// V is the value.
	V T
}

// Get returns the value.
func (b Box[T]) Get() T { return b.V }

// Pair gains a type parameter.
type Pair[K comparable] struct{}

// NewGeneric is new.
func NewGeneric[T any](a T) {}

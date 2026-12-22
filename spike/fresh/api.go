// Package fresh is a fixture of breaking changes that are tried for the first time.
package fresh

import (
	"fmt"
	"io"
)

// Sizer has a method that changes.
type Sizer interface {
	// Size returns the size.
	Size() int
}

// Combo embeds Sizer.
type Combo interface {
	Sizer
}

// Inner has a method that is removed.
type Inner struct{}

// Do does.
func (Inner) Do() {}

// Outer embeds Inner.
type Outer struct {
	Inner
}

// Set has a constraint that is tightened.
type Set[T comparable] struct{}

// Gen is generic.
type Gen[T any] struct{}

// Get returns the value.
func (Gen[T]) Get() T { var z T; return z }

// Extra is removed.
func (Gen[T]) Extra() {}

// The letters, one of which is removed.
const (
	// LA is zero.
	LA = iota
	// LB is one.
	LB
	// LC is two.
	LC
)

// Var takes ints.
func Var(a ...int) {}

// Two returns two values.
func Two() (int, error) { return 0, nil }

// Rec has a slice.
type Rec struct {
	// Items are the items.
	Items []int
}

// Ch takes a channel.
func Ch(c chan int) {}

// Pick returns a stringer.
func Pick() fmt.Stringer { return nil }

// RW embeds a reader.
type RW interface {
	io.Reader
}

// Meth has an exported method that becomes unexported.
type Meth struct{}

// Public is public.
func (Meth) Public() {}

// V is a variable.
var V int

// Arr has an array.
type Arr struct {
	// Pts are the points.
	Pts [3]int
}

// Ints takes a slice.
func Ints(a []int) {}

// ID is a string.
type ID string

// Deprecated: Old is going away.
func Old() {}

// St is generic with a value receiver.
type St[T any] struct{}

// Val has a value receiver.
func (s St[T]) Val() {}

// The removable pair.
const (
	// KeepConst stays.
	KeepConst = 1
	// DropConst goes.
	DropConst = 2
)

// Base has a method.
type Base struct{}

// Hello says hello.
func (Base) Hello() {}

// Wrapper embeds Base.
type Wrapper struct {
	Base
}

// Pair has two type parameters.
type Pair[K comparable, V any] struct{}

// Mutable is an array variable.
var Mutable = [2]int{}

// Res returns an int.
func Res() int { return 0 }

// MyInt is a defined type.
type MyInt int

// Gen2 is the target of an alias.
type Gen2[T any] struct{}

// IntSet is an alias to an instance.
type IntSet = Gen2[int]

// Promoted has a field that is removed.
type Promoted struct {
	// Name is the name.
	Name string
	// Gone is removed.
	Gone int
}

// Holder embeds a struct whose field is removed.
type Holder struct {
	Promoted
}

// Opt is a function type.
type Opt func(*Holder)

// WithName builds an option.
func WithName(s string) Opt { return nil }

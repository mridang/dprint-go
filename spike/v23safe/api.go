// Package v23safe documents the non-breaking fixtures of the v23 round.
package v23safe

import (
	"fmt"
	"io"
)

// Sealed is an interface that no outside code can implement.
type Sealed interface {
	sealed()
	// A does a.
	A()
	// B does b.
	B()
}

// Rec has two fields.
type Rec struct {
	// B is second.
	B string
	// A is first.
	A int
}

const (
	// X2 is two.
	X2 = 2
	// X1 is one.
	X1 = 1
)

// Tagged has a tag.
type Tagged struct {
	// A is tagged.
	A int `json:"a,omitempty"`
}

// Named is a named interface.
type Named interface{ M() }

// Lit takes an interface literal.
func Lit(v Named) {}

// Ints is a named slice.
type Ints []int

// Sl takes a slice.
func Sl(v Ints) {}

// Emb embeds nothing yet.
type Emb struct {
	// A is a field.
	A int
	embedded
}

type embedded struct {
	// X is promoted.
	X int
}

// Inner has one method.
type Inner struct{}

// M1 is the first method.
func (Inner) M1() {}

// M2 is the second method.
func (Inner) M2() {}

// Outer embeds Inner.
type Outer struct {
	Inner
}

// Three is three.
const Three = 3

// Arr holds an array.
type Arr struct {
	// Pts has three points.
	Pts [Three]int
}

// List is a generic list.
type List[T any] []T

// IntList is a list of ints.
type IntList = List[int]

// Sum sums a list.
func Sum(l IntList) int { return 0 }

// Six is six.
const Six = 2 * 3

// Four is four.
const Four = 1 << 2

// Greeting greets.
const Greeting = "hello"

// GP is generic.
func GP[T any](v T) {}

// GS is a generic struct.
type GS[T any] struct {
	// V is the value.
	V T
}

// Either is a union.
type Either interface{ int | string }

// GU takes a union.
func GU[T int | string](v T) {}

// Base is a base.
type Base struct{}

// Extra is extra.
type Extra struct{}

// Child embeds Base.
type Child struct {
	Base
}

// Helper has a private method.
type Helper struct{}

func (Helper) helper() {}

// Rd reads.
type Rd interface {
	Read(p []byte) (int, error)
}

// V1 is one.
var V1 = 1

// V2 is two.
var V2 = 2

// Callback is a function type.
type Callback func(int)

// Cb takes a function.
func Cb(f func(int)) {}

// Blank ignores its argument.
func Blank(_ int) {}

// Res has named results.
func Res() (n int, err error) { return 0, nil }

// Str has no String method.
type Str struct{}

var _ = fmt.Sprint
var _ io.Reader

// END

// Package v23safe holds the v23 non-breaking fixtures.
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
}

// Rec has two fields.
type Rec struct {
	// A is first.
	A int
	// B is second.
	B string
}

const (
	// X1 is one.
	X1 = 1
	// X2 is two.
	X2 = 2
)

// Tagged has a tag.
type Tagged struct {
	// A is tagged.
	A int `json:"a"`
}

// Named is a named interface.
type Named interface{ M() }

// Lit takes an interface literal.
func Lit(v interface{ M() }) {}

// Ints is a named slice.
type Ints []int

// Sl takes a slice.
func Sl(v []int) {}

// Emb embeds nothing yet.
type Emb struct {
	// A is a field.
	A int
}

type embedded struct {
	// X is promoted.
	X int
}

// Inner has one method.
type Inner struct{}

// M1 is the first method.
func (Inner) M1() {}

// Outer embeds Inner.
type Outer struct {
	Inner
}

// Three is three.
const Three = 3

// Arr holds an array.
type Arr struct {
	// Pts has three points.
	Pts [3]int
}

// List is a generic list.
type List[T any] []T

// IntList is a list of ints.
type IntList = List[int]

// Sum sums a list.
func Sum(l List[int]) int { return 0 }

// Six is six.
const Six = 6

// Four is four.
const Four = 4

// Greeting greets.
const Greeting = "hel" + "lo"

// GP is generic.
func GP[E any](v E) {}

// GS is a generic struct.
type GS[E any] struct {
	// V is the value.
	V E
}

// Either is a union.
type Either interface{ int | string }

// GU takes a union.
func GU[T Either](v T) {}

// Base is a base.
type Base struct{}

// Extra is extra.
type Extra struct{}

// Child embeds Base.
type Child struct {
	Base
	Extra
}

// Helper has a private method.
type Helper struct{}

// Help helps.
func (Helper) Help() {}

// Rd reads.
type Rd interface {
	io.Reader
}

var (
	// V1 is one.
	V1 = 1
	// V2 is two.
	V2 = 2
)

// Callback is a function type.
type Callback func(int)

// Cb takes a function.
func Cb(f Callback) {}

// Blank ignores its argument.
func Blank(n int) {}

// Res has named results.
func Res() (int, error) { return 0, nil }

// Str has no String method.
type Str struct{}

var _ = fmt.Sprint
var _ io.Reader

// String describes it.
func (Str) String() string { return "" }

// END

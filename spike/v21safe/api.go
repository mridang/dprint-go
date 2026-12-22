// Package v21safe holds the v21 non-breaking fixtures.
package v21safe

import "fmt"

// Tagged has struct tags.
type Tagged struct {
	// A has one tag.
	A int `json:"a" xml:"a"`
	// B has two tags.
	B int `xml:"b" json:"b"`
}

// Six is an expression constant.
const Six = 6

// Target is an alias target.
type Target struct{}

// Extra is new.
func (Target) Extra() {}

// Al is an alias of Target.
type Al = Target

type embedded struct{}

// Prom is promoted.
func (embedded) Prom() {}

// Holder embeds an unexported type.
type Holder struct {
	embedded
}

// Stringish needs two methods.
type Stringish interface {
	fmt.Stringer
}

// Map maps a value.
func Map[A, B any](v A, f func(A) B) B { return f(v) }

// Ring is a generic ring.
type Ring[T any] struct{ V T }

// Get gets the value.
func (r Ring[E]) Get() E { return r.V }

var (
	// Alone is a lone variable.
	Alone = 1
)

const (
	// SoloConst is a lone constant.
	SoloConst = 1
)

// Reader reads.
type Reader interface{ Read() }

// Writer writes.
type Writer interface{ Write() }

// Closer closes.
type Closer interface{ Close() }

// RW embeds interfaces.
type RW interface {
	// Read reads.
	Read()
	// Write writes.
	Write()
}

// Expanded lists its methods.
type Expanded interface {
	Reader
	Closer
}

// Order has two fields.
type Order struct {
	// Y is y.
	Y int
	// X is x.
	X int
}

// Unused has a parameter that is not used.
func Unused(a int, b int) {}

// Res2 has named results.
func Res2() (n int, err error) { return }

// Svc is a service.
type Svc interface {
	// Do does.
	Do(a int)
}

// A1 and B1 are variables.
var A1, B1 = 1, 2

// Send sends on a channel.
func Send(c chan int) {}

// Recv returns a receive-only channel.
func Recv() <-chan int { return nil }

// Id returns its argument.
func Id(v any) any { return v }

// Base2 is an alias.
type Base2 = int

// Chain is an alias.
type Chain = int

// Cmp is comparable.
type Cmp struct {
	// A is a.
	A int
}

// Body has a body.
func Body() int { return 1 }

// Limit has a doc.
const Limit = 3

// END

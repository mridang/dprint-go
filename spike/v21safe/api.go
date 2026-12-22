// Package v21safe holds the non-breaking fixtures of the v21 round.
package v21safe

import "fmt"

// Tagged has struct tags.
type Tagged struct {
	// A has one tag.
	A int `json:"a"`
	// B has two tags.
	B int `json:"b" xml:"b"`
}

// Six is an expression constant.
const Six = 2 * 3

// Target is an alias target.
type Target struct{}

// Al is an alias of Target.
type Al = Target

type embedded struct{}

// Holder embeds an unexported type.
type Holder struct {
	embedded
}

// Stringish needs two methods.
type Stringish interface {
	fmt.Stringer
	Len() int
}

// Map maps a value.
func Map[T, U any](v T, f func(T) U) U { return f(v) }

// Ring is a generic ring.
type Ring[T any] struct{ V T }

// Get gets the value.
func (r Ring[T]) Get() T { return r.V }

// Alone is a lone variable.
var Alone = 1

// SoloConst is a lone constant.
const SoloConst = 1

// Movable moves to another file.
func Movable() {}

// Reader reads.
type Reader interface{ Read() }

// Writer writes.
type Writer interface{ Write() }

// Closer closes.
type Closer interface{ Close() }

// RW embeds interfaces.
type RW interface {
	Reader
	Writer
}

// Expanded lists its methods.
type Expanded interface {
	// Read reads.
	Read()
	// Close closes.
	Close()
}

// Order has two fields.
type Order struct {
	// X is x.
	X int
	// Y is y.
	Y int
}

// Unused has a parameter that is not used.
func Unused(a int, _ int) {}

// Res2 has named results.
func Res2() (int, error) { return 0, nil }

// Svc is a service.
type Svc interface {
	// Do does.
	Do(b int)
}

// A1 and B1 are variables.
var A1, B1 = 3, 4

// Send sends on a channel.
func Send(c <-chan int) {}

// Recv returns a receive-only channel.
func Recv() chan int { return nil }

// Id returns its argument.
func Id[T any](v T) T { return v }

// Base2 is an alias.
type Base2 = int

// Chain is an alias.
type Chain = Base2

// Cmp is comparable.
type Cmp struct {
	// A is a.
	A int
	hid string
}

// Body has a body.
func Body() int { return body2() }

func body2() int { return 1 }

// Limit has a longer doc now.
const Limit = 3

// NewAlias is new.
type NewAlias = Target

// Ordered2 is new.
type Ordered2 interface {
	~int | ~string
}

// END

// Package v21fresh holds the v21 breaking fixtures.
package v21fresh

import "fmt"

// K is a typed constant.
const K int = 5

// Gone is exported.
type Gone struct{}

// Bt has a method.
type Bt struct{}

// M is a method.
func (Bt) M() {}

// A aliases Bt.
type A = Bt

// S has a constrained type parameter.
type S[T fmt.Stringer] struct{ V T }

// Chd has a channel field.
type Chd struct {
	// Ch is a channel.
	Ch chan int
}

// Hk has a func field.
type Hk struct {
	// Hook is called.
	Hook func(int)
}

// Buf has an array field.
type Buf struct {
	// B is an array.
	B [4]byte
}

// Op is comparable.
type Op struct {
	// A is a.
	A int
}

// Max is a constant.
const Max = 10

// Sv is a service.
type Sv interface {
	// Do does.
	Do(a int)
}

// Pt has a pointer field.
type Pt struct {
	// P is a pointer.
	P *int
}

// Get gets a value.
func Get() int { return 0 }

// Box2 has one type parameter.
type Box2[T any] struct{ V T }

// St2 is a struct.
type St2 struct{}

// Mp has a map field.
type Mp struct {
	// M is a map.
	M map[string]int
}

// Vr is variadic.
func Vr(a ...int) {}

// Ic reads.
type Ic interface {
	// Read reads.
	Read()
}

// Closer closes.
type Closer interface {
	// Close closes.
	Close()
}

// Num is a type set.
type Num interface {
	~int | ~string
}

// Removed is a variable.
var Removed = 1

// G is generic.
func G[T any](v T) {}

// Open is open.
type Open interface {
	// Do does.
	Do()
}

// END

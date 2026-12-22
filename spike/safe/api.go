// Package safe is a fixture of changes that do not break callers.
package safe

import (
	"io"
	"os"
)

// Plain returns a value.
func Plain(a int) int { return a + 2 }

// Doc is documented in a clearer way, with more words.
func Doc() {}

// Rn takes a parameter that is renamed.
func Rn(renamed int) int { return renamed }

// Named returns named results.
func Named() (count int, failure error) { return }

// Dep is old.
//
// Deprecated: use Plain.
func Dep() {}

// Opt takes no options.
func Opt(a int, more ...int) {}

// Sink takes a writer.
func Sink(w io.Writer) {}

// Stdin returns standard input.
func Stdin() *os.File { return os.Stdin }

// Take takes a file.
func Take(f io.Reader) {}

// Loose has a constraint.
func Loose[T any](a T) {}

// Wide has a type set.
func Wide[T ~int | ~int64](a T) {}

// Nums is a constraint.
type Nums interface {
	~int | ~int64
}

// Box is a struct that holds a value.
type Box struct {
	// A is the main field.
	A      int
	hidden string
	// B is a new field.
	B int
}

// M has a value receiver.
func (x Box) M() int { return x.A }

// P has a pointer receiver.
func (b Box) P() {}

// Doer has two methods.
type Doer interface {
	// Undo undoes.
	Undo()
	// Do does.
	Do()
}

// Consts is a block.
const (
	// One is one.
	One = 1
	// Two is two.
	Two = 2
	// Three is three.
	Three = 3
)

// Color is an enum.
type Color int

// The colors.
const (
	// Red is red.
	Red Color = iota
	// Green is green.
	Green
	// Blue is blue.
	Blue
)

// Limit is a variable.
var Limit = 20

// Handler is a func variable.
var Handler = func() int { return 1 }

// Typed has an implicit type.
var Typed = 1

func helper() {}

type secret struct{}

// Cb is a func type.
type Cb func(a int)

// Stack is a generic type.
type Stack[T any] struct {
	items []T
}

// Push pushes.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// First is first.
func First() {}

// Second is second.
func Second() {}

// Third is third.
func Third() {}

// Mover is moved later.
type Mover struct{}

func unexportedToExported() {}

// Counter has a tag-less struct.
type Counter struct {
	// N is the count.
	N int
}

// Inc increments.
func (c *Counter) Inc() { c.N++ }

// END

// Package v25 is a verification fixture.
package v25

// Half is a constant.
const Half = 0.5

// HalfReal is a constant.
const HalfReal = 0.5

// Raw is a constant.
const Raw = "x"

// RawReal is a constant.
const RawReal = "x"

// GC is generic.
func GC[T interface{ comparable }](v T) {}

// GCReal is generic.
func GCReal[T any](v T) {}

// Grid has cells.
type Grid struct {
	// Cells holds cells.
	Cells [4]int
	// CellsReal holds cells.
	CellsReal [4]int
}

// Base25 is a base.
type Base25 struct{}

// Wrap25 embeds a pointer.
type Wrap25 struct {
	*Base25
}

// WrapRemoved embeds a base.
type WrapRemoved struct {
	Base25
	N int
}

// OldName is a function.
func OldName() {}

// Hidden is exported.
func Hidden() {}

// Gen is a function.
func Gen[T any](v T) {}

// Color is an enum.
type Color int

// Color values.
const (
	Red Color = iota
	Green
	Blue
)

// Shape is an interface.
type Shape interface {
	// Area returns the area.
	Area() float64
}

// Closer is an interface.
type Closer interface {
	// Close closes.
	Close() error
	// Flush flushes.
	Flush() error
}

// Var takes variadic.
func Var(xs ...int) {}

// Rec has a method.
type Rec struct{}

// Do is a method.
func (r *Rec) Do() {}

// Fields has fields.
type Fields struct {
	// A is a.
	A int
	// B is b.
	B int
}

// Documented has docs.
func Documented() {}

// Dep is a function.
func Dep() {}

// Alias is a defined type.
type Alias int

// Ret returns an int.
func Ret() int { return 0 }

// Opt takes a param.
func Opt(a int) {}

// Ptr takes a pointer.
func Ptr(p *int) {}

// Mp takes a map.
func Mp(m map[string]int) {}

// Sl takes a slice.
func Sl(s []string) {}

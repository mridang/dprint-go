// Package v25 is a verification fixture.
package v25

// Half is a constant.
const Half = 1.0 / 2

// HalfReal is a constant.
const HalfReal = 0.75

// Raw is a constant.
const Raw = `x`

// RawReal is a constant.
const RawReal = `y`

// GC is generic.
func GC[T comparable](v T) {}

// GCReal is generic.
func GCReal[T comparable](v T) {}

// Grid has cells.
type Grid struct {
	// Cells holds cells.
	Cells [2 * 2]int
	// CellsReal holds cells.
	CellsReal [5]int
}

// Base25 is a base.
type Base25 struct{}

// Wrap25 embeds a pointer.
type Wrap25 struct {
	Base25
}

// WrapRemoved embeds a base.
type WrapRemoved struct {
	N int
}

// NewName is a function.
func NewName() {}

func hidden() {}

// Gen is a function.
func Gen[T any, U any](v T) {}

// Color is an enum.
type Color int

// Color values.
const (
	Red Color = iota
	Yellow
	Green
	Blue
)

// Shape is an interface.
type Shape interface {
	// Area returns the area.
	Area() float64
	// Perimeter returns the perimeter.
	Perimeter() float64
}

// Closer is an interface.
type Closer interface {
	// Close closes.
	Close() error
}

// Var takes variadic.
func Var(xs []int) {}

// Rec has a method.
type Rec struct{}

// Do is a method.
func (r Rec) Do() {}

// Fields has fields.
type Fields struct {
	// A is a.
	A int
	// B is b.
	B int
	// C is c.
	C int
}

// Documented has much better docs now.
// It explains everything in great detail.
func Documented() {}

// Dep is a function.
//
// Deprecated: use Documented.
func Dep() {}

// Alias is a type alias.
type Alias = int

// Ret returns an int64.
func Ret() int64 { return 0 }

// Opt takes a param.
func Opt(a int, b ...int) {}

// Ptr takes a value.
func Ptr(p int) {}

// Mp takes a map.
func Mp(m map[string]int64) {}

// Sl takes a slice.
func Sl(s []string, extra string) {}

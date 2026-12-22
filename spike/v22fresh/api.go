// Package v22fresh holds the v22 breaking fixtures.
package v22fresh

// Rm22 has a method.
type Rm22 struct{}

// Keep keeps.
func (Rm22) Keep() {}

// Flds has fields.
type Flds struct {
	// ren is renamed.
	ren int
	// Any is an int.
	Any int
}

// Itf22 is an interface.
type Itf22 interface {
	// Old is old.
	Old()
	// New is new.
	New()
}

// Res22 returns a value.
func Res22() {}

// Td is a struct.
type Td int

// Fv is a function.
func Fv() {}

// Vc is a variable.
var Vc = 1

// Base3 is a base.
type Base3 struct{}

// Hi says hi.
func (Base3) Hi() {}

// Wrap2 embeds Base3.
type Wrap2 struct {
	Base3
}

// G2 is generic.
func G2[T any](v T) {}

// Cmp is generic over any.
func Cmp[T any](v T) {}

// Req takes one parameter.
func Req(a int) {}

// Rename22 will be renamed.
func Rename22() {}

// Keeper has a stable method.
type Keeper struct{}

// Stay stays.
func (Keeper) Stay() {}

// END

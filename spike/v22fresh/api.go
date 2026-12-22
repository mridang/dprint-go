// Package v22fresh holds the v22 breaking fixtures.
package v22fresh

// Rm22 has a method.
type Rm22 struct{}

// Do does.
func (Rm22) Do() {}

// Keep keeps.
func (Rm22) Keep() {}

// Flds has fields.
type Flds struct {
	// Gone goes away.
	Gone int
	// Ren is renamed.
	Ren int
	// Any is an int.
	Any int
}

// Itf22 is an interface.
type Itf22 interface {
	// Old is old.
	Old()
}

// Res22 returns a value.
func Res22() int { return 0 }

// Td is a struct.
type Td struct{}

// Fv is a function.
var Fv = func() {}

// Vc is a variable.
const Vc = 1

// Base3 is a base.
type Base3 struct{}

// Hi says hi.
func (Base3) Hi() {}

// Wrap2 embeds Base3.
type Wrap2 struct {
}

// G2 is generic.
func G2(v any) {}

// Cmp is generic over any.
func Cmp[T comparable](v T) {}

// Req takes one parameter.
func Req(a, b int) {}

// Rename22 will be renamed.
func Renamed22() {}

// Keeper has a stable method.
type Keeper struct{}

// Stay stays.
func (Keeper) Stay() {}

// END

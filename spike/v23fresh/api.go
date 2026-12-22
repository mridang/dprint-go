// Package v23fresh holds the v23 breaking fixtures.
package v23fresh

// MaxV is the maximum.
const MaxV = 10

// Level is a level.
type Level int

// TC is a typed constant.
const TC Level = 1

// Port is the port.
const Port = 80

// GA is generic.
func GA[T any](v T) {}

// GT is a generic type.
type GT[T any] struct {
	// V is the value.
	V T
}

// Num is a number set.
type Num interface{ int | float64 }

// GN takes a number.
func GN[T Num](v T) {}

// Ba has the method M.
type Ba struct{}

// M does it.
func (Ba) M() {}

// Bb has the method N.
type Bb struct{}

// N does it.
func (Bb) N() {}

// Child embeds Ba.
type Child struct {
	Ba
}

// Moved moves away.
func Moved() {}

// OldVar is old.
var OldVar = 1

// OldT is old.
type OldT struct{}

// Re reorders.
func Re(a int, b string) {}

const (
	// CA is zero.
	CA = iota
	// CB is one.
	CB
)

// Option configures.
type Option func()

// New makes things.
func New(opts ...Option) {}

// Itf has a method.
type Itf interface {
	// Do does it.
	Do(v int)
}

// Rec has a map.
type Rec struct {
	// M maps.
	M map[string]int
}

// Fres has a function field.
type Fres struct {
	// F is a callback.
	F func() int
}

// Config configures.
type Config struct{}

// Cfg is the config pointer.
var Cfg *Config

// END

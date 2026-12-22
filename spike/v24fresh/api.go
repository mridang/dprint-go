// Package v24fresh holds the v24 breaking fixtures.
package v24fresh

import "io"

// Index has a map field.
type Index struct {
	// ByName maps names.
	ByName map[string]int
}

// Dur24 is a defined type.
type Dur24 int

// Al24 is an alias.
type Al24 = int

// Swap takes two values.
func Swap(a int, b string) {}

// Impl24 is an implementation.
type Impl24 struct{}

// Iface24 is an interface.
type Iface24 interface {
	// M does.
	M()
}

// M does.
func (*Impl24) M() {}

// Mk24 returns the implementation.
func Mk24() *Impl24 { return nil }

// Source24 is an interface that embeds a reader.
type Source24 interface {
	io.Reader
}

// Base24 is a base.
type Base24 struct {
	// N is the number.
	N int
}

// Wrap24 embeds a pointer.
type Wrap24 struct {
	*Base24
}

// Fn24 is a function type.
type Fn24 func(int)

// Step24 is an interface with a method.
type Step24 interface {
	// Do does.
	Do(int)
}

// Feed has a channel field.
type Feed struct {
	// Ch is the channel.
	Ch chan int
}

// Package v22safe holds the v22 non-breaking fixtures.
package v22safe

import "fmt"

// IntAlias is an alias of int.
type IntAlias = int

// Anyp takes an empty interface.
func Anyp(v interface{}) {}

// Bytep takes bytes.
func Bytep(b []byte) {}

// Runer returns a rune.
func Runer() rune { return 0 }

// Holder22 holds an int.
type Holder22 struct {
	// F is an int.
	F int
}

// Stringp takes a stringer.
func Stringp(s fmt.Stringer) {}

// Opaque22 has a hidden field.
type Opaque22 struct {
	// Pub is public.
	Pub int
	hid int
}

// MovedType moves to another file.
type MovedType struct{}

// Hello says hello.
func (MovedType) Hello() {}

// Nodoc has no doc yet.
func Nodoc() {}

// Doced has a doc.
func Doced() {}

// Handler22 is a func type.
type Handler22 func(r int)

// Reader22 reads.
type Reader22 interface{ Read() }

// Var22 is a variable.
var Var22 = compute22()

func compute22() int { return 2 }

// Spin spins.
//
//go:noinline
func Spin() {}

// Grp has grouped parameters.
func Grp(a int, b int) {}

// Multi has a one-line signature.
func Multi(
	first int,
	second string,
	third bool,
) {
}

const priv22 = 2

// UsesPriv uses a private constant.
func UsesPriv() int { return priv22 }

// Counter22 counts.
type Counter22 struct{ n int }

// Inc increments.
func (c *Counter22) Inc() { c.n++ }

// NewIface22 is new.
type NewIface22 interface {
	Reader22
	Close()
}

// Reset resets.
func (c *Counter22) Reset() { c.n = 0 }

// END

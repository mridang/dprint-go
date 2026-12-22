// Package v22safe holds the v22 non-breaking fixtures.
package v22safe

import f "fmt"

// IntAlias is an alias of int.
type IntAlias = int

// Anyp takes an empty interface.
func Anyp(v any) {}

// Bytep takes bytes.
func Bytep(b []uint8) {}

// Runer returns a rune.
func Runer() int32 { return 0 }

// Holder22 holds an int.
type Holder22 struct {
	// F is an int.
	F IntAlias
}

// Stringp takes a stringer.
func Stringp(s f.Stringer) {}

// Opaque22 has a hidden field.
type Opaque22 struct {
	// Pub is public.
	Pub int
	hid2 int
}

// Nodoc now has a proper doc.
func Nodoc() {}

func Doced() {}

// Handler22 is a func type.
type Handler22 func(req int)

// Reader22 reads.
type Reader22 interface{ Read() }

// Var22 is a variable.
var Var22 = 1

// Spin spins.
func Spin() {}

// Grp has grouped parameters.
func Grp(a, b int) {}

// Multi has a one-line signature.
func Multi(first int, second string, third bool) {}

const priv22 = 1

// UsesPriv uses a private constant.
func UsesPriv() int { return priv22 }

// Counter22 counts.
type Counter22 struct{ n int }

// Inc increments.
func (c *Counter22) Inc() { c.n++ }

// END

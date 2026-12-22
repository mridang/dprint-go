// Package v24safe holds the v24 fixtures that are not breaking.
package v24safe

// Half is a float constant.
const Half = 0.5

// Mask is a hexadecimal constant.
const Mask = 0xFF

// Raw is an interpreted string constant.
const Raw = "x"

// Neg is a negative constant.
const Neg = -1

// Reader24 reads.
type Reader24 interface {
	// Read reads.
	Read() int
}

// Writer24 writes.
type Writer24 interface {
	// Write writes.
	Write(v int)
}

// Both24 embeds two interfaces.
type Both24 interface {
	Reader24
	Writer24
}

// Many takes a slice of values.
func Many(v []interface{}) {}

// Dict returns a map.
func Dict() map[string]interface{} { return nil }

// Log takes any number of values.
func Log(v ...interface{}) {}

// GR is a generic function.
func GR[T any](v T) {}

// Box24 is a generic type.
type Box24[T any] struct {
	// V is the value.
	V T
}

// GC has an inline constraint.
func GC[T interface{ comparable }](v T) {}

// Doer24 does things.
type Doer24 interface {
	// Do does.
	Do(int)
}

// Named24 returns a number.
func Named24() int { return 0 }

// Pair24 has grouped fields.
type Pair24 struct {
	// A is the first.
	A, B int
}

// Grid has an array field.
type Grid struct {
	// Cells are the cells.
	Cells [4]int
}

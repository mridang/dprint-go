// Package extra is a fixture for less common changes.
package extra

// Base is embedded.
type Base struct{}

// Comparable is comparable.
type Comparable struct {
	// A is a field.
	A int
	// S makes it incomparable.
	S []int
}

// PtrEmbed embeds a pointer.
type PtrEmbed struct {
	Base
}

// Handler has an interface method whose parameters change.
type Handler interface {
	// Handle handles.
	Handle(a int, b int) error
}

// Sizer is an interface with an embedded one.
type Sizer interface {
	// Size returns the size.
	Size() int
}

// Combined embeds Sizer.
type Combined interface {
	Sizer
	// Extra is new.
	Extra()
}

// ErrCode is an error type.
type ErrCode int

// Error implements error.
func (e *ErrCode) Error() string { return "" }

// Fail returns an error.
func Fail() *ErrCode { return nil }

// Untyped is an untyped constant.
const Untyped int8 = 1

// NewName is renamed as a type.
type NewName struct{}

// Generic is a generic type with a method.
type Generic[T any] struct{}

// Do is a method on the generic type.
func (g Generic[T]) Do(v []T) {}

// Callback takes a function whose signature changes.
func Callback(f func(string) int) {}

// Slice returns a slice.
func Slice() [3]int { return [3]int{} }

// Mapper takes a map.
func Mapper(m map[string]string) {}

// Embedded gives a field type that moves into a method set.
type Embedded struct {
	// Name is the name.
	Name *string
}

// Stringer is implemented.
type Stringer struct{}



// Opts is an options struct.
type Opts struct {
	// Level is the level.
	Level int
}

// New builds Opts.
func New(o Opts) {}

// Chan is a channel returning function.
func Chan() <-chan int { return nil }

// Iface is an interface that gains an unexported method.
type Iface interface {
	// M is a method.
	M()
	m()
}

// Ptr is a pointer return.
func Ptr() Opts { return Opts{} }

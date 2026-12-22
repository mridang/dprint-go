// Package spike is a fixture that exercises breaking change detection.
package spike

// Base is a type that other types embed.
type Base struct{}

// Other is a second type that other types embed.
type Other struct{}

// Impl is a concrete type.
type Impl struct{}

// Reader reads.
type Reader interface {
	// Read reads.
	Read() string
}

// RemoveFunc is removed.
func RemoveFunc() {}

// ChangeParamType changes the type of its parameter.
func ChangeParamType(a int) {}

// AddParam gains a required parameter.
func AddParam(a int, b int) {}

// RemoveParam loses a parameter.
func RemoveParam(a int) {}

// ReorderParams swaps its parameters.
func ReorderParams(b string, a int) {}

// ChangeReturn changes its return type.
func ChangeReturn(a int) string { return "" }

// AddReturn gains a second result.
func AddReturn() (int, error) { return 0, nil }

// DropError loses its error result.
func DropError() int { return 0 }

// Variadic becomes a slice parameter.
func Variadic(xs []int) {}

// NonVariadic becomes variadic.
func NonVariadic(xs ...int) {}

// RenamedFunc is renamed.
func RenamedFunc() {}

// ParamName only renames its parameter.
func ParamName(a int) {}

// PtrParam changes from a pointer to a value parameter.
func PtrParam(p int) {}

// ChanParam narrows the channel direction.
func ChanParam(c <-chan int) {}

// ReturnConcrete returns an interface instead of a concrete type.
func ReturnConcrete() Reader { return nil }

// FuncToVar becomes a variable.
var FuncToVar = func() {}

// WillHide becomes unexported.
func willHide() {}

func willExpose() {}

// RemovedStruct is removed.
type RemovedStruct struct{}

// RemovedIface is removed.
type RemovedIface interface {
	// A is a method.
	A()
}

// IfaceRemoveMethod loses a method.
type IfaceRemoveMethod interface {
	// Keep stays.
	Keep()
	// Drop is removed.
	Drop()
}

// IfaceAddMethod gains a method.
type IfaceAddMethod interface {
	// Keep stays.
	Keep()
}

// IfaceEmbedChanged changes the interface that it embeds.
type IfaceEmbedChanged interface {
	Reader
}

// Account has fields that change.
type Account struct {
	// Removed is removed.
	Removed string
	// Typed changes type.
	Typed int
	// Tagged changes its tag.
	Tagged string `json:"tagged"`
	// Array changes length.
	Array [4]int
	// Mapped changes its key type.
	Mapped map[string]int
	// Hidden becomes unexported.
	Hidden int
	// Keep stays.
	Keep string
}

// EmbRemoved loses its embedded type.
type EmbRemoved struct {
	Base
}

// EmbChanged changes its embedded type.
type EmbChanged struct {
	Base
}

// EmbAdded gains an embedded type.
type EmbAdded struct{}

// Counter has methods that change.
type Counter struct{}

// RemoveValue is removed.
func (c Counter) RemoveValue() int { return 0 }

// RemovePtr is removed.
func (c *Counter) RemovePtr() {}

// ValueToPtr changes from a value to a pointer receiver.
func (c Counter) ValueToPtr() {}

// PtrToValue changes from a pointer to a value receiver.
func (c *Counter) PtrToValue() {}

// ChangeMethodParam changes its parameter type.
func (c Counter) ChangeMethodParam(a int) {}

// ChangeMethodReturn changes its return type.
func (c *Counter) ChangeMethodReturn() int { return 0 }

// MethodVariadic becomes a slice parameter.
func (c Counter) MethodVariadic(xs ...string) {}

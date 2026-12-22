// Package spike is a fixture that exercises breaking change detection.
package spike

import "fmt"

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
func ChangeParamType(a string) {}

// AddParam gains a required parameter.
func AddParam(a int) {}

// RemoveParam loses a parameter.
func RemoveParam(a, b int) {}

// ReorderParams swaps its parameters.
func ReorderParams(a int, b string) {}

// ChangeReturn changes its return type.
func ChangeReturn(a int) int { return a }

// AddReturn gains a second result.
func AddReturn() int { return 0 }

// DropError loses its error result.
func DropError() (int, error) { return 0, nil }

// Variadic becomes a slice parameter.
func Variadic(xs ...int) {}

// NonVariadic becomes variadic.
func NonVariadic(xs []int) {}

// RenameMe is renamed.
func RenameMe() {}

// ParamName only renames its parameter.
func ParamName(a int) {}

// PtrParam changes from a pointer to a value parameter.
func PtrParam(p *int) {}

// ChanParam narrows the channel direction.
func ChanParam(c chan int) {}

// ReturnConcrete returns an interface instead of a concrete type.
func ReturnConcrete() *Impl { return nil }

// FuncToVar becomes a variable.
func FuncToVar() {}

// WillHide becomes unexported.
func WillHide() {}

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
	// Added is new.
	Added()
}

// IfaceEmbedChanged changes the interface that it embeds.
type IfaceEmbedChanged interface {
	fmt.Stringer
}

// Account has fields that change.
type Account struct {
	// Removed is removed.
	Removed string
	// Typed changes type.
	Typed string
	// Tagged changes its tag.
	Tagged string `json:"renamed"`
	// Array changes length.
	Array [8]int
	// Mapped changes its key type.
	Mapped map[int]int
	// Hidden becomes unexported.
	hidden int
	// Keep stays.
	Keep string
}

// EmbRemoved loses its embedded type.
type EmbRemoved struct {
	Base
}

// EmbChanged changes its embedded type.
type EmbChanged struct {
	Other
}

// EmbAdded gains an embedded type.
type EmbAdded struct {
	Base
}

// Counter has methods that change.
type Counter struct{}

// RemoveValue is removed.
func (c Counter) RemoveValue() int { return 0 }

// RemovePtr is removed.
func (c *Counter) RemovePtr() {}

// ValueToPtr changes from a value to a pointer receiver.
func (c *Counter) ValueToPtr() {}

// PtrToValue changes from a pointer to a value receiver.
func (c Counter) PtrToValue() {}

// ChangeMethodParam changes its parameter type.
func (c Counter) ChangeMethodParam(a string) {}

// ChangeMethodReturn changes its return type.
func (c *Counter) ChangeMethodReturn() string { return "" }

// MethodVariadic becomes a slice parameter.
func (c Counter) MethodVariadic(xs []string) {}

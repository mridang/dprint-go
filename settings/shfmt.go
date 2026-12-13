// Package settings holds the configuration types that users write in their
// dprint configuration for each formatter plugin.
package settings

// Shfmt is the configuration for the shfmt plugin. It maps a subset of shfmt
// options. The defaults aim to match shfmt's own defaults.
type Shfmt struct {
	// Indent is the number of spaces to indent with. Zero means tabs, as shfmt does by default.
	Indent int `json:"indent"`
	// OperatorNextLine places binary operators at the start of a line.
	OperatorNextLine bool `json:"operatorNextLine"`
	// SpaceRedirects puts a space before redirect operators.
	SpaceRedirects bool `json:"spaceRedirects"`
	// KeepPadding keeps alignment spaces.
	KeepPadding bool `json:"keepPadding"`
	// FunctionNextLine places the body of a function on the line after its declaration.
	FunctionNextLine bool `json:"functionNextLine"`
	// SwitchCaseIndent indents the cases of a switch statement.
	SwitchCaseIndent bool `json:"switchCaseIndent"`
	// KeepComments preserves comments.
	KeepComments bool `json:"keepComments"`
	// Language is the shell dialect to parse: "auto" (the default), "posix", "bash" or "mksh".
	Language string `json:"language"`
}

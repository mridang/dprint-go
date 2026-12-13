package dprint //nolint:testpackage // the spec is a unit check of this package

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"unicode"
)

const wasmExportPrefix = "//go:wasmexport "

// snakeCase turns a PascalCase method name into the snake_case export name.
func snakeCase(name string) string {
	var b strings.Builder

	runes := []rune(name)
	for i, r := range runes {
		if i > 0 && (unicode.IsUpper(r) || (unicode.IsDigit(r) && !unicode.IsDigit(runes[i-1]))) {
			b.WriteRune('_')
		}

		b.WriteRune(unicode.ToLower(r))
	}

	return b.String()
}

// exportsOf returns the set of names declared with //go:wasmexport in a command file.
func exportsOf(t *testing.T, path string) map[string]bool {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	exports := map[string]bool{}

	for _, group := range file.Comments {
		for _, comment := range group.List {
			if name, ok := strings.CutPrefix(comment.Text, wasmExportPrefix); ok {
				exports[strings.TrimSpace(name)] = true
			}
		}
	}

	return exports
}

// methodsOf returns the export names of the methods declared on the given receiver type.
func methodsOf(t *testing.T, path, receiver string) map[string]bool {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	methods := map[string]bool{}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 {
			continue
		}

		recv := fn.Recv.List[0].Type
		if star, isStar := recv.(*ast.StarExpr); isStar {
			recv = star.X
		}

		if ident, isIdent := recv.(*ast.Ident); isIdent && ident.Name == receiver {
			methods[snakeCase(fn.Name.Name)] = true
		}
	}

	return methods
}

// TestWasmEntryPointsMatchExports fails when a plugin's //go:wasmexport names differ from
// the methods declared on its type in index.go.
func TestWasmEntryPointsMatchExports(t *testing.T) {
	commands, err := filepath.Glob(filepath.Join("cmd", "*", "main.go"))
	if err != nil {
		t.Fatalf("glob commands: %v", err)
	}

	if len(commands) == 0 {
		t.Fatal("no command files found under cmd/")
	}

	for _, command := range commands {
		dir := filepath.Base(filepath.Dir(command))

		exports := exportsOf(t, command)
		if len(exports) == 0 {
			continue
		}

		receiver := strings.ToUpper(dir[:1]) + dir[1:]
		methods := methodsOf(t, "index.go", receiver)

		var missing, extra []string

		for name := range exports {
			if !methods[name] {
				missing = append(missing, name)
			}
		}

		for name := range methods {
			if !exports[name] {
				extra = append(extra, name)
			}
		}

		sort.Strings(missing)
		sort.Strings(extra)

		if len(missing) > 0 || len(extra) > 0 {
			t.Errorf("plugin %s: index.go methods on %s differ from wasmexport names; "+
				"missing methods for %v, unexported methods %v", dir, receiver, missing, extra)
		}
	}
}

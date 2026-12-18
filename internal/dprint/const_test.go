package dprint

import "testing"

func TestSchemaURL(t *testing.T) {
	got := SchemaURL("gofmt")
	want := "https://github.com/mridang/dprint-go/releases/latest/download/gofmt.schema.json"
	if got != want {
		t.Fatalf("SchemaURL = %q; want %q", got, want)
	}
}

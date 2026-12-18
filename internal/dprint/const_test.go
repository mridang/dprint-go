package dprint_test

import (
	"testing"

	"github.com/mridang/dprint-go/internal/dprint"
)

func TestSchemaURL(t *testing.T) {
	got := dprint.SchemaURL("gofmt")
	want := "https://github.com/mridang/dprint-go/releases/latest/download/gofmt.schema.json"
	if got != want {
		t.Fatalf("SchemaURL = %q; want %q", got, want)
	}
}

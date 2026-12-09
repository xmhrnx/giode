package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The checked-in schema matches the Styles source: run go generate ./
// after changing styles.
func TestSchemaUpToDate(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "ui", "styles")
	want, err := Generate(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("ui/styles/schema.json is out of date: run go run ./internal/cmd/stylesschema")
	}
}

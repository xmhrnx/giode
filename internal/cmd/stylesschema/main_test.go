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
	for _, path := range []string{filepath.Join(dir, "schema.json"), filepath.Join("..", "..", "..", "cli", "internal", "gox", "schema.json")} {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date, run go generate .", path)
		}
	}
}

package storage

import (
	"errors"
	"os"
	"testing"
)

func TestReopen(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	ctx := t.Context()
	name := "test" + t.Name()
	d, err := Open(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.Put(ctx, "a", []byte("saved")); err != nil {
		t.Fatal(err)
	}
	if err = d.Batch(ctx, Change{Key: "a", Delete: true}, Change{}); err == nil {
		t.Fatal("empty key")
	}
	d.Close()
	d, err = Open(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if b, err := d.Get(ctx, "a"); err != nil || string(b) != "saved" {
		t.Fatal(b, err)
	}
	if err = d.Delete(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err = d.Get(ctx, "a"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

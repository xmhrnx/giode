package offline

import (
	"context"
	"errors"
	"testing"

	"github.com/xmhrnx/giode/v2/system/storage"
)

func TestRetryAfterReopen(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	ctx := t.Context()
	db, err := storage.Open(ctx, t.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	q, err := Open(ctx, db, "test")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"a", "a", "b"} {
		if err = q.Enqueue(ctx, k, k); err != nil {
			t.Fatal(err)
		}
	}
	err = q.Flush(ctx, func(_ context.Context, op Operation) error {
		if op.ID == "b" {
			return errors.New("offline")
		}
		return nil
	})
	if err == nil {
		t.Fatal("expected failure")
	}
	q, err = Open(ctx, db, "test")
	if err != nil {
		t.Fatal(err)
	}
	var ids string
	err = q.Flush(ctx, func(_ context.Context, op Operation) error { ids += op.ID; return nil })
	if err != nil || ids != "b" {
		t.Fatal(err, ids)
	}
}

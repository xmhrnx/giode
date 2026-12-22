// Package storage provides durable key-value storage with atomic batches.
// Each database name is scoped to the app (the origin in a browser).
package storage

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"sync"
)

var valid = regexp.MustCompile("^[a-zA-Z0-9_-]{1,100}$")

type DB struct {
	mu     sync.RWMutex
	driver backend
	closed bool
}

// Change deletes Key when Delete is set. Empty values are valid.
type Change struct {
	Key    string
	Value  []byte
	Delete bool
}

func Open(ctx context.Context, name string) (*DB, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !valid.MatchString(name) {
		return nil, errors.New("storage: invalid name")
	}
	b, err := open(ctx, name)
	if err != nil {
		return nil, err
	}
	return &DB{driver: b}, nil
}
func (d *DB) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	return d.driver.close()
}
func (d *DB) Batch(ctx context.Context, changes ...Change) error {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		return os.ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, v := range changes {
		if v.Key == "" {
			return errors.New("storage: empty key")
		}
	}
	return d.driver.batch(ctx, changes)
}
func (d *DB) Get(ctx context.Context, key string) ([]byte, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		return nil, os.ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return d.driver.get(ctx, key)
}
func (d *DB) Put(ctx context.Context, key string, value []byte) error {
	return d.Batch(ctx, Change{Key: key, Value: value})
}
func (d *DB) Delete(ctx context.Context, key string) error {
	return d.Batch(ctx, Change{Key: key, Delete: true})
}
func (d *DB) Save(ctx context.Context, key string, value any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return d.Put(ctx, key, b)
}
func (d *DB) Load(ctx context.Context, key string, dest any) error {
	b, err := d.Get(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dest)
}

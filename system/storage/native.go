//go:build !js

package storage

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/xmhrnx/giode/v2/system/files"
	bolt "go.etcd.io/bbolt"
)

type backend struct{ db *bolt.DB }

var bucket = []byte("entries")

func open(ctx context.Context, name string) (backend, error) {
	dir, err := files.DataDir()
	if err != nil {
		return backend{}, err
	}
	db, err := bolt.Open(filepath.Join(dir, name+".db"), 0600, &bolt.Options{Timeout: time.Second})
	return backend{db}, err
}
func (b backend) close() error { return b.db.Close() }
func (b backend) get(ctx context.Context, k string) (out []byte, err error) {
	err = b.db.View(func(tx *bolt.Tx) error {
		s := tx.Bucket(bucket)
		if s == nil {
			return os.ErrNotExist
		}
		v := s.Get([]byte(k))
		if v == nil {
			return os.ErrNotExist
		}
		out = bytes.Clone(v)
		return ctx.Err()
	})
	return
}
func (b backend) batch(ctx context.Context, changes []Change) error {
	return b.db.Update(func(tx *bolt.Tx) error {
		s, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		for _, v := range changes {
			if v.Delete {
				err = s.Delete([]byte(v.Key))
			} else {
				err = s.Put([]byte(v.Key), v.Value)
			}
			if err != nil {
				return err
			}
		}
		return ctx.Err()
	})
}

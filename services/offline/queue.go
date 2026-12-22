// Package offline persists a FIFO of JSON operations. Delivery is at least
// once. Use the operation ID as an idempotency key at the server.
package offline

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/xmhrnx/giode/v2/system/connectivity"
	"github.com/xmhrnx/giode/v2/system/storage"
)

type Operation struct {
	ID      string
	Payload json.RawMessage
}
type Queue struct {
	db      *storage.DB
	name    string
	mu      sync.Mutex
	drain   sync.Mutex
	pending []Operation
	wake    chan struct{}
}

func Open(ctx context.Context, d *storage.DB, name string) (*Queue, error) {
	q := &Queue{db: d, name: "queue:" + name, wake: make(chan struct{}, 1)}
	if err := d.Load(ctx, q.name, &q.pending); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return q, nil
}
func (q *Queue) Enqueue(ctx context.Context, id string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if id == "" {
		return errors.New("offline: missing operation ID")
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, op := range q.pending {
		if op.ID == id {
			return nil
		}
	}
	next := append(q.pending, Operation{id, raw})
	if err := q.db.Save(ctx, q.name, next); err != nil {
		return err
	}
	q.pending = next
	select {
	case q.wake <- struct{}{}:
	default:
	}
	return nil
}
func (q *Queue) Flush(ctx context.Context, send func(context.Context, Operation) error) error {
	q.drain.Lock()
	defer q.drain.Unlock()
	for {
		q.mu.Lock()
		if len(q.pending) == 0 {
			q.mu.Unlock()
			return nil
		}
		op := q.pending[0]
		q.mu.Unlock()
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := send(ctx, op); err != nil {
			return err
		}
		q.mu.Lock()
		err := q.db.Save(ctx, q.name, q.pending[1:])
		if err == nil {
			q.pending[0] = Operation{}
			q.pending = q.pending[1:]
		}
		q.mu.Unlock()
		if err != nil {
			return err
		}
	}
}

// Run retries failed operations with bounded exponential backoff. New
// operations and a restored connection wake the queue immediately.
func (q *Queue) Run(ctx context.Context, send func(context.Context, Operation) error) error {
	changes := connectivity.Watch(ctx, 0)
	var retry <-chan time.Time
	backoff := time.Second
	online := true
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case s, ok := <-changes:
			if !ok {
				return ctx.Err()
			}
			online = s.Online
		case <-q.wake:
		case <-retry:
		}
		retry = nil
		if !online {
			continue
		}
		if err := q.Flush(ctx, send); err != nil {
			retry = time.After(backoff)
			backoff = min(backoff*2, time.Minute)
		} else {
			backoff = time.Second
		}
	}
}

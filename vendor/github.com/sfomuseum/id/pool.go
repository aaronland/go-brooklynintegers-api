package id

import (
	"context"
	"errors"
)

// ErrPoolEmpty is returned by Pool.Pop when the pool contains no IDs.
var ErrPoolEmpty = errors.New("pool is empty")

// Pool is a source agnostic store of pre-generated IDs. IDs are removed
// in the order they were added (FIFO). Implementations must be safe for
// concurrent use.
type Pool[T Id] interface {
	// Push adds an ID to the pool.
	Push(context.Context, T) error
	// Pop removes and returns the oldest ID in the pool or ErrPoolEmpty.
	Pop(context.Context) (T, error)
	// Len returns the number of IDs currently in the pool.
	Len(context.Context) (int, error)
	// Close releases any resources held by the pool.
	Close() error
}

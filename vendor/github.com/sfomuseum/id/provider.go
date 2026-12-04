package id

import (
	"context"
)

// Provider generates new IDs of type T. Implementations must be safe for
// concurrent use.
type Provider[T Id] interface {
	// NewId returns a new ID.
	NewId(context.Context) (T, error)
	// Close releases any resources held by the provider.
	Close() error
}

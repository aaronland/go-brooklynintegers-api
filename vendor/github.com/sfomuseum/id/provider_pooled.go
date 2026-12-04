package id

import (
	"context"
	"errors"
	"fmt"
)

// PooledProviderOptions are the options for NewPooledProviderWithOptions.
type PooledProviderOptions[T Id] struct {
	// Provider is the source of IDs used to fill the pool.
	Provider Provider[T]
	// Pool holds pre-fetched IDs.
	Pool Pool[T]
	// PoolSize is the target number of IDs to keep in the pool.
	PoolSize int
	// MinPoolSize is the level at or below which a background refresh is started.
	MinPoolSize int
}

// NewPooledProvider creates a Provider[T] from a provider URI. If pool_uri is
// not empty the provider is wrapped in a ProxyProvider backed by the Pool
// created from that URI (using the default pool sizes); otherwise the source
// provider is returned as is.
func NewPooledProvider[T Id](ctx context.Context, provider_uri string, pool_uri string) (Provider[T], error) {

	pr, err := NewProviderFromURI[T](ctx, provider_uri)

	if err != nil {
		return nil, fmt.Errorf("failed to create source provider: %w", err)
	}

	if pool_uri == "" {
		return pr, nil
	}

	pl, err := NewPoolFromURI[T](ctx, pool_uri)

	if err != nil {
		pr.Close()
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	return NewPooledProviderWithOptions(ctx, &PooledProviderOptions[T]{
		Provider:    pr,
		Pool:        pl,
		PoolSize:    DefaultPoolSize,
		MinPoolSize: DefaultPoolSize / 2,
	})
}

// NewPooledProviderWithOptions wraps a Provider in a ProxyProvider backed by a
// Pool. On error the provider and pool in opts are closed.
func NewPooledProviderWithOptions[T Id](ctx context.Context, opts *PooledProviderOptions[T]) (Provider[T], error) {

	if opts == nil {
		return nil, errors.New("options are required")
	}

	px, err := NewProxyProvider(ctx, &ProxyProviderOptions[T]{
		Provider:    opts.Provider,
		Pool:        opts.Pool,
		PoolSize:    opts.PoolSize,
		MinPoolSize: opts.MinPoolSize,
	})

	if err != nil {

		if opts.Provider != nil {
			opts.Provider.Close()
		}

		if opts.Pool != nil {
			opts.Pool.Close()
		}

		return nil, err
	}

	return px, nil
}

package id

import (
	"context"
	"errors"
	"sync"
)

// DefaultPoolSize is the pool size used when none is specified.
const DefaultPoolSize = 10

// ErrProxyProviderClosed is returned by a ProxyProvider used after Close.
var ErrProxyProviderClosed = errors.New("proxy provider is closed")

var (
	_ Provider[int64]  = (*ProxyProvider[int64])(nil)
	_ Provider[string] = (*ProxyProvider[string])(nil)
)

// ProxyProviderOptions are the options for NewProxyProvider.
type ProxyProviderOptions[T Id] struct {
	// Provider is the source of IDs used to fill the pool.
	Provider Provider[T]
	// Pool holds pre-fetched IDs. Defaults to a new MemoryPool. The
	// ProxyProvider takes ownership of the pool and closes it on Close.
	Pool Pool[T]
	// PoolSize is the target number of IDs to keep in the pool. Defaults to
	// DefaultPoolSize.
	PoolSize int
	// MinPoolSize is the level at or below which a background refresh is
	// started. Defaults to half of PoolSize.
	MinPoolSize int
}

// ProxyProvider draws IDs from a Pool which is filled from another Provider.
type ProxyProvider[T Id] struct {
	source      Provider[T]
	pool        Pool[T]
	poolSize    int
	minPoolSize int
	mu          sync.Mutex
	refreshing  bool
	closed      bool
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

// NewProxyProvider creates a ProxyProvider from options and synchronously
// fills the pool before returning. A source Provider is required. MinPoolSize
// is capped below PoolSize and a negative value is an error.
func NewProxyProvider[T Id](ctx context.Context, opts *ProxyProviderOptions[T]) (*ProxyProvider[T], error) {

	if opts == nil || opts.Provider == nil {
		return nil, errors.New("source provider is required")
	}

	poolSize := opts.PoolSize

	if poolSize <= 0 {
		poolSize = DefaultPoolSize
	}

	minPoolSize := opts.MinPoolSize

	if minPoolSize < 0 {
		return nil, errors.New("min pool size cannot be negative")
	}

	if minPoolSize == 0 {
		minPoolSize = poolSize / 2
	}

	if minPoolSize >= poolSize {
		minPoolSize = poolSize - 1
	}

	pool := opts.Pool

	if pool == nil {
		pool, _ = NewMemoryPool[T](ctx, "memory://")
	}

	pr_ctx, cancel := context.WithCancel(context.Background())

	p := &ProxyProvider[T]{
		source:      opts.Provider,
		pool:        pool,
		poolSize:    poolSize,
		minPoolSize: minPoolSize,
		ctx:         pr_ctx,
		cancel:      cancel,
	}

	if err := p.Refresh(ctx); err != nil {
		cancel()
		return nil, err
	}

	return p, nil
}

// NewId returns the oldest ID in the pool, starting a background refresh when
// the pool falls to MinPoolSize. If the pool is empty the ID is generated
// directly by the source provider. It returns ErrProxyProviderClosed after Close.
func (p *ProxyProvider[T]) NewId(ctx context.Context) (T, error) {

	var zero T

	err := ctx.Err()

	if err != nil {
		return zero, err
	}

	if p.isClosed() {
		return zero, ErrProxyProviderClosed
	}

	v, err := p.pool.Pop(ctx)

	switch {
	case err == nil:

		n, err := p.pool.Len(ctx)

		if err == nil && n <= p.minPoolSize {
			p.startAsyncRefresh()
		}

		return v, nil

	case errors.Is(err, ErrPoolEmpty):
		p.startAsyncRefresh()
		return p.source.NewId(ctx)
	default:
		return zero, err
	}
}

// Refresh fills the pool from the source provider up to the pool size.
func (p *ProxyProvider[T]) Refresh(ctx context.Context) error {

	for {

		err := ctx.Err()

		if err != nil {
			return err
		}

		if p.isClosed() {
			return ErrProxyProviderClosed
		}

		n, err := p.pool.Len(ctx)

		if err != nil {
			return err
		}

		if n >= p.poolSize {
			return nil
		}

		v, err := p.source.NewId(ctx)

		if err != nil {
			return err
		}

		if err := p.pool.Push(ctx, v); err != nil {
			return err
		}
	}
}

// Len returns the number of IDs currently in the pool.
func (p *ProxyProvider[T]) Len(ctx context.Context) (int, error) {
	return p.pool.Len(ctx)
}

// Close stops background refreshes and closes the pool.
func (p *ProxyProvider[T]) Close() error {

	p.mu.Lock()

	if p.closed {
		p.mu.Unlock()
		return nil
	}

	p.closed = true
	p.mu.Unlock()

	p.cancel()
	p.wg.Wait()

	return p.pool.Close()
}

func (p *ProxyProvider[T]) isClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

func (p *ProxyProvider[T]) startAsyncRefresh() {

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed || p.refreshing {
		return
	}

	p.refreshing = true
	p.wg.Add(1)

	go func() {

		defer p.wg.Done()

		defer func() {
			p.mu.Lock()
			p.refreshing = false
			p.mu.Unlock()
		}()

		_ = p.Refresh(p.ctx)
	}()
}

package id

import (
	"context"
	"errors"
	"fmt"

	"github.com/aaronland/go-roster/v2"
)

// ProviderInitializationFunc creates a Provider[T] from a URI.
type ProviderInitializationFunc[T Id] = roster.Factory[Provider[T]]

// PoolInitializationFunc creates a Pool[T] from a URI.
type PoolInitializationFunc[T Id] = roster.Factory[Pool[T]]

// One registry per supported concrete ID type so that callers never need
// to name T when working with URIs. Implementations register themselves
// from init() using RegisterProvider and RegisterPool.
var (
	int64Providers  = roster.NewRegistry[Provider[int64]]()
	stringProviders = roster.NewRegistry[Provider[string]]()

	int64Pools  = roster.NewRegistry[Pool[int64]]()
	stringPools = roster.NewRegistry[Pool[string]]()
)

func registryFor[V any, T Id](int64r, stringr any) (*roster.Registry[V], error) {
	var zero T
	var r any

	switch any(zero).(type) {
	case int64:
		r = int64r
	case string:
		r = stringr
	default:
		return nil, fmt.Errorf("URI constructors are not supported for ID type %T", zero)
	}

	return r.(*roster.Registry[V]), nil
}

// RegisterProvider registers fn as the constructor for scheme. fn may return
// any concrete type implementing Provider[T]. Only the int64 and string ID
// types are supported. An error is returned if fn is nil, T is unsupported or
// the scheme is already registered.
func RegisterProvider[T Id, P Provider[T]](scheme string, fn func(context.Context, string) (P, error)) error {
	if fn == nil {
		return errors.New("constructor is required")
	}

	r, err := registryFor[Provider[T], T](int64Providers, stringProviders)

	if err != nil {
		return err
	}

	return r.Register(context.Background(), scheme, ProviderFactory[T](fn))
}

// RegisterPool registers fn as the constructor for scheme. fn may return any
// concrete type implementing Pool[T]. Only the int64 and string ID types are
// supported. An error is returned if fn is nil, T is unsupported or the scheme
// is already registered.
func RegisterPool[T Id, P Pool[T]](scheme string, fn func(context.Context, string) (P, error)) error {
	if fn == nil {
		return errors.New("constructor is required")
	}

	r, err := registryFor[Pool[T], T](int64Pools, stringPools)

	if err != nil {
		return err
	}

	return r.Register(context.Background(), scheme, PoolFactory[T](fn))
}

// MustRegisterProvider is like RegisterProvider but panics on error. It is
// intended for use in init functions.
func MustRegisterProvider[T Id, P Provider[T]](scheme string, fn func(context.Context, string) (P, error)) {
	if err := RegisterProvider(scheme, fn); err != nil {
		panic(err)
	}
}

// MustRegisterPool is like RegisterPool but panics on error. It is intended
// for use in init functions.
func MustRegisterPool[T Id, P Pool[T]](scheme string, fn func(context.Context, string) (P, error)) {
	if err := RegisterPool(scheme, fn); err != nil {
		panic(err)
	}
}

// NewProviderFromURI creates a Provider[T] from a URI whose scheme has been
// registered for T.
func NewProviderFromURI[T Id](ctx context.Context, uri string) (Provider[T], error) {
	r, err := registryFor[Provider[T], T](int64Providers, stringProviders)

	if err != nil {
		return nil, err
	}

	return r.New(ctx, uri)
}

// NewPoolFromURI creates a Pool[T] from a URI whose scheme has been
// registered for T.
func NewPoolFromURI[T Id](ctx context.Context, uri string) (Pool[T], error) {
	r, err := registryFor[Pool[T], T](int64Pools, stringPools)

	if err != nil {
		return nil, err
	}

	return r.New(ctx, uri)
}

// ProviderFactory adapts a constructor returning a concrete provider type to
// a ProviderInitializationFunc, avoiding typed-nil interfaces on error.
func ProviderFactory[T Id, P Provider[T]](fn func(context.Context, string) (P, error)) ProviderInitializationFunc[T] {
	return func(ctx context.Context, uri string) (Provider[T], error) {
		p, err := fn(ctx, uri)

		if err != nil {
			return nil, err
		}

		return p, nil
	}
}

// PoolFactory is the Pool equivalent of ProviderFactory.
func PoolFactory[T Id, P Pool[T]](fn func(context.Context, string) (P, error)) PoolInitializationFunc[T] {
	return func(ctx context.Context, uri string) (Pool[T], error) {
		p, err := fn(ctx, uri)

		if err != nil {
			return nil, err
		}

		return p, nil
	}
}

// NewInt64Pool creates a Pool[int64] from a URI.
func NewInt64Pool(ctx context.Context, uri string) (Pool[int64], error) {
	return NewPoolFromURI[int64](ctx, uri)
}

// NewStringPool creates a Pool[string] from a URI.
func NewStringPool(ctx context.Context, uri string) (Pool[string], error) {
	return NewPoolFromURI[string](ctx, uri)
}

// NewInt64Provider creates a Provider[int64] from a URI.
func NewInt64Provider(ctx context.Context, uri string) (Provider[int64], error) {
	return NewProviderFromURI[int64](ctx, uri)
}

// NewStringProvider creates a Provider[string] from a URI.
func NewStringProvider(ctx context.Context, uri string) (Provider[string], error) {
	return NewProviderFromURI[string](ctx, uri)
}

// Int64ProviderSchemes returns the registered Provider[int64] URI schemes.
func Int64ProviderSchemes(ctx context.Context) []string {
	return int64Providers.Schemes(ctx)
}

// StringProviderSchemes returns the registered Provider[string] URI schemes.
func StringProviderSchemes(ctx context.Context) []string {
	return stringProviders.Schemes(ctx)
}

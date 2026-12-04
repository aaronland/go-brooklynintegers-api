# id

Go package providing a generic interface for unique identifiers, URI-configurable ID providers, and pools of pre-generated IDs.

```
import "github.com/sfomuseum/id"
```

## Documentation

[![Go Reference](https://pkg.go.dev/badge/github.com/sfomuseum/id.svg)](https://pkg.go.dev/github.com/sfomuseum/id)

## Concepts

| Concept | Description |
|---------|-------------|
| `Id` | Type constraint: any type whose underlying type is `string` or `int64`. |
| `Provider[T]` | Generates new IDs (`NewId(ctx)`). |
| `Pool[T]` | A FIFO store of pre-generated IDs (`Push`, `Pop`, `Len`, `Close`). `Pop` returns `ErrPoolEmpty` when there is nothing to return. |
| `ProxyProvider[T]` | A `Provider` that serves IDs from a `Pool` which is refilled in the background from a source `Provider`. |

Providers and pools are created from URIs. Implementations register themselves under a URI scheme, separately for `int64` and `string` IDs, so callers never need to know the concrete types.

## Built in providers

| Scheme | ID type | Description | URI parameters |
|--------|---------|-------------|----------------|
| `snowflake://` | `int64` | Twitter-style snowflake IDs. | `node` (0-1023, default `0`). Every generator must use a distinct node to guarantee uniqueness. |
| `uuid://` | `string` | Version 4 (random) UUIDs. | None. |
| `random://` | `string` | Random strings. | `length`, `chars` (integers); `ascii`, `alphanumeric`, `base32` (booleans). Defaults come from [aaronland/go-string](https://github.com/aaronland/go-string). |

For example:

```
snowflake://?node=7
random://?length=12&alphanumeric=true
```

## Pools

| Scheme | Description |
|--------|-------------|
| `memory://` | In-process pool. Contents are lost on `Close`. |
| `sql://` | `database/sql` backed pool. The whole URI is used as a [sfomuseum/go-database](https://github.com/sfomuseum/go-database) database URI, for example `sql://sqlite?dsn=pool.db`. An empty URI uses a private in-memory SQLite database. |

The SQL pool creates an `id_pool` table if necessary (schemas for SQLite, MySQL and PostgreSQL live in `sql/tables`). IDs are stored as unique text and removed oldest-first inside a transaction, so a table can safely be shared by several processes and each ID is handed out once. Pushing an ID that is already in the pool returns an error. SQLite (via `modernc.org/sqlite`) is built in; other drivers must be imported by your application.

## Usage

### Create a provider from a URI

```
ctx := context.Background()

pr, _ := id.NewInt64Provider(ctx, "snowflake://?node=1")
defer pr.Close()

n, _ := pr.NewId(ctx)
```

`NewStringProvider`, and the generic `NewProviderFromURI[T]`, work the same way:

```
pr, _ := id.NewStringProvider(ctx, "uuid://")
```

### Pooled providers

`NewPooledProvider` wraps a provider in a `ProxyProvider` backed by a pool. If the pool URI is empty the plain provider is returned.

```go
pr, _ := id.NewPooledProvider[int64](ctx, "snowflake://", "sql://sqlite?dsn=pool.db")
defer pr.Close()

n, _ := pr.NewId(ctx)
```

The pool is filled to `DefaultPoolSize` (10) before the constructor returns. When it drops to half that size a background refresh tops it up again; if it is ever empty, IDs are generated directly by the source provider. Closing the `ProxyProvider` stops refreshes and closes the pool. Later calls return `ErrProxyProviderClosed`.

For control over sizes use `NewPooledProviderWithOptions` or `NewProxyProvider`:

```
px, err := id.NewProxyProvider(ctx, &id.ProxyProviderOptions[string]{
	Provider:    source,
	Pool:        pool,          // defaults to a MemoryPool
	PoolSize:    100,           // defaults to DefaultPoolSize
	MinPoolSize: 25,            // defaults to PoolSize / 2
})
```

### Using a pool directly

```
pl, _ := id.NewStringPool(ctx, "memory://")
defer pl.Close()

_ = pl.Push(ctx, "abc")

v, err := pl.Pop(ctx)

if errors.Is(err, id.ErrPoolEmpty) {
	// nothing available
}
```

### Helper methods

```
id.AsString(int64(42))              // "42"
n, err := id.FromString[int64]("42") // 42
id.IsInt64(n)                        // true
id.IsString("x")                     // true
```

### Registering your own provider or pool

Constructors have the signature `func(context.Context, string) (P, error)` where `P` implements `Provider[T]` (or `Pool[T]`). Register them from `init()`:

```
func init() {
	id.MustRegisterProvider[string]("custom", NewCustomProvider)
}
```

Use `RegisterProvider` / `RegisterPool` if you want an error instead of a panic. Only `int64` and `string` IDs are supported by the registries. `Int64ProviderSchemes` and `StringProviderSchemes` list what is registered.

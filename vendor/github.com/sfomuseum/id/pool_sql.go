package id

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite"

	sfom_sql "github.com/sfomuseum/go-database/sql"
	idsql "github.com/sfomuseum/id/sql"
	"github.com/sfomuseum/id/sql/tables"
)

func init() {
	MustRegisterPool[int64]("sql", NewSQLPool[int64])
	MustRegisterPool[string]("sql", NewSQLPool[string])
}

// NewSQLPool creates a SQLPool. It handles URIs with the "sql" scheme, which
// are passed unchanged to NewSQLPoolWithOptions as the database URI, for
// example: sql://sqlite?dsn=pool.db
// An empty URI uses a private in-memory SQLite database.
func NewSQLPool[T Id](ctx context.Context, uri string) (*SQLPool[T], error) {

	_, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	p, err := NewSQLPoolWithOptions[T](ctx, &SQLPoolOptions{
		DatabaseURI: uri,
	})

	if err != nil {
		return nil, err
	}

	return p, nil
}

// SQLPoolOptions are the options for NewSQLPoolWithOptions.
type SQLPoolOptions struct {
	// DatabaseURI is the go-database URI used to open the database. If empty
	// a shared in-memory SQLite database is used.
	DatabaseURI string
}

// SQLPool is a database/sql backed Pool implementation. IDs are stored as
// strings and removed in insertion order. It is safe to share a table
// between multiple processes.
type SQLPool[T Id] struct {
	db         *sql.DB
	push_sql   string
	peek_sql   string
	delete_sql string
	len_sql    string
}

var _ Pool[int64] = (*SQLPool[int64])(nil)

// NewSQLPoolWithOptions creates a SQLPool from explicit options. The database
// is opened and the id_pool table is created if necessary. The returned pool
// owns the database connection and closes it on Close.
func NewSQLPoolWithOptions[T Id](ctx context.Context, opts *SQLPoolOptions) (*SQLPool[T], error) {

	if opts.DatabaseURI == "" {
		opts.DatabaseURI = "sql://sqlite?dsn=:memory:&cache=shared"
	}

	in_memory := idsql.IsInMemoryDatabaseURI(opts.DatabaseURI)

	db, err := sfom_sql.OpenWithURI(ctx, opts.DatabaseURI)

	if err != nil {
		return nil, err
	}

	// Every connection to ":memory:" is its own empty database, so the
	// default in-memory database must use exactly one connection or
	// concurrent callers would not see the pool table.
	if in_memory {
		db.SetMaxOpenConns(1)
	}

	id_pool_table, err := tables.NewIdPoolTableWithDatabase(ctx, db)

	if err != nil {
		return nil, err
	}

	config_opts := &sfom_sql.ConfigureDatabaseOptions{
		CreateTablesIfNecessary: true,
		Tables: []sfom_sql.Table{
			id_pool_table,
		},
	}

	err = sfom_sql.ConfigureDatabase(ctx, db, config_opts)

	if err != nil {
		return nil, err
	}

	driver := sfom_sql.Driver(db)

	ph := func(n int) string {

		switch driver {
		case sfom_sql.POSTGRES_DRIVER:
			return fmt.Sprintf("$%d", n)
		default:
			return "?"
		}
	}

	table_name := id_pool_table.Name()

	return &SQLPool[T]{
		db:         db,
		push_sql:   fmt.Sprintf("INSERT INTO %s (id) VALUES (%s)", table_name, ph(1)),
		peek_sql:   fmt.Sprintf("SELECT seq, id FROM %s ORDER BY seq LIMIT 1", table_name),
		delete_sql: fmt.Sprintf("DELETE FROM %s WHERE seq = %s", table_name, ph(1)),
		len_sql:    fmt.Sprintf("SELECT COUNT(*) FROM %s", table_name),
	}, nil
}

// Push adds v to the end of the pool.
func (p *SQLPool[T]) Push(ctx context.Context, v T) error {
	_, err := p.db.ExecContext(ctx, p.push_sql, AsString(v))
	return err
}

// Pop removes and returns the oldest ID, or ErrPoolEmpty if there is none.
// Each ID is delivered to exactly one caller, even across processes.
func (p *SQLPool[T]) Pop(ctx context.Context) (T, error) {

	var zero T

	// Another consumer may claim the oldest row between our SELECT and
	// DELETE; when that happens (no rows deleted) try again.

	for {
		v, claimed, err := p.tryPop(ctx)

		if err != nil {
			return zero, err
		}

		if claimed {
			return v, nil
		}
	}
}

func (p *SQLPool[T]) tryPop(ctx context.Context) (T, bool, error) {

	var zero T

	tx, err := p.db.BeginTx(ctx, nil)

	if err != nil {
		return zero, false, err
	}

	defer tx.Rollback()

	var (
		seq int64
		str string
	)

	err = tx.QueryRowContext(ctx, p.peek_sql).Scan(&seq, &str)

	if errors.Is(err, sql.ErrNoRows) {
		return zero, false, ErrPoolEmpty
	}

	if err != nil {
		return zero, false, err
	}

	res, err := tx.ExecContext(ctx, p.delete_sql, seq)

	if err != nil {
		return zero, false, err
	}

	n, err := res.RowsAffected()

	if err != nil {
		return zero, false, err
	}

	if n == 0 {
		return zero, false, nil
	}

	v, err := FromString[T](str)

	if err != nil {
		return zero, false, err
	}

	if err := tx.Commit(); err != nil {
		return zero, false, err
	}

	return v, true, nil
}

// Len returns the number of IDs currently in the pool.
func (p *SQLPool[T]) Len(ctx context.Context) (int, error) {
	var n int
	err := p.db.QueryRowContext(ctx, p.len_sql).Scan(&n)
	return n, err
}

// Close closes the underlying database connection.
func (p *SQLPool[T]) Close() error {
	return p.db.Close()
}

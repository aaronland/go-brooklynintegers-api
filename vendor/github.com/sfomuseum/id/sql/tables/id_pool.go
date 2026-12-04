package tables

import (
	"context"
	"database/sql"
	"fmt"

	sfom_sql "github.com/sfomuseum/go-database/sql"
)

// ID_POOL_TABLE_NAME is the name of the table backing id.SQLPool.
const ID_POOL_TABLE_NAME string = "id_pool"

// IdPoolTable is the sfom_sql.Table describing the ID pool table.
type IdPoolTable struct {
	sfom_sql.Table
	name string
}

// NewIdPoolTableWithDatabase creates the table definition and creates the
// table in db if it does not already exist.
func NewIdPoolTableWithDatabase(ctx context.Context, db *sql.DB) (sfom_sql.Table, error) {

	t, err := NewIdPoolTable(ctx)

	if err != nil {
		return nil, fmt.Errorf("Failed to create '%s' table, %w", ID_POOL_TABLE_NAME, err)
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, sfom_sql.InitializeTableError(t, err)
	}

	return t, nil
}

// NewIdPoolTable creates the table definition without touching a database.
func NewIdPoolTable(ctx context.Context) (sfom_sql.Table, error) {

	t := IdPoolTable{
		name: ID_POOL_TABLE_NAME,
	}

	return &t, nil
}

// Name returns the table name.
func (t *IdPoolTable) Name() string {
	return t.name
}

// Schema returns the CREATE TABLE statement for the driver of db.
func (t *IdPoolTable) Schema(db *sql.DB) (string, error) {
	return sfom_sql.LoadSchema(db, SCHEMA_FS, ID_POOL_TABLE_NAME)
}

// InitializeTable creates the table in db if necessary.
func (t *IdPoolTable) InitializeTable(ctx context.Context, db *sql.DB) error {
	return sfom_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord is not implemented and always returns an error.
func (t *IdPoolTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return fmt.Errorf("Not implemented")
}

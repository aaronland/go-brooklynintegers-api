// Package tables defines the SQL tables used by the id package.
package tables

import (
	"embed"
)

// SCHEMA_FS contains the per-driver table schemas (*.schema).
//
//go:embed *.schema
var SCHEMA_FS embed.FS

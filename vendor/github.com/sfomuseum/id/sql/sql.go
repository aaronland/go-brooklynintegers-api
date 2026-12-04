// Package sql provides helpers shared by SQL-backed implementations.
package sql

import (
	"net/url"
	"strings"
)

// IsInMemoryDatabaseURI returns true if the ?dsn= parameter of uri describes
// an in-memory SQLite database: ":memory:", "file::memory:..." or any DSN
// with "mode=memory".
func IsInMemoryDatabaseURI(uri string) bool {

	u, err := url.Parse(uri)

	if err != nil {
		return false
	}

	q := u.Query()
	dsn := q.Get("dsn")

	return strings.Contains(dsn, ":memory:") ||
		strings.Contains(dsn, "mode=memory") ||
		q.Get("mode") == "memory"
}

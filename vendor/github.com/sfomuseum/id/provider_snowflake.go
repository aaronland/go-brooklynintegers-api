package id

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/bwmarrin/snowflake"
)

func init() {
	MustRegisterProvider[int64]("snowflake", NewSnowflakeProvider)
}

// SnowflakeProvider is a Provider that generates Twitter-style snowflake
// IDs. IDs are unique as long as every generator uses a distinct node
// number (0-1023).
type SnowflakeProvider struct {
	node *snowflake.Node
}

var _ Provider[int64] = (*SnowflakeProvider)(nil)

// NewSnowflakeProviderWithNode creates a SnowflakeProvider for the given node
// number, which must be between 0 and 1023.
func NewSnowflakeProviderWithNode(node int64) (*SnowflakeProvider, error) {

	n, err := snowflake.NewNode(node)

	if err != nil {
		return nil, err
	}

	return &SnowflakeProvider{node: n}, nil
}

// NewId returns a new snowflake ID or ctx.Err() if ctx is done.
func (p *SnowflakeProvider) NewId(ctx context.Context) (int64, error) {

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	return p.node.Generate().Int64(), nil
}

// Close is a no-op.
func (p *SnowflakeProvider) Close() error {
	return nil
}

// NewSnowflakeProvider creates a SnowflakeProvider. It handles: snowflake://?node=N (default 0)
func NewSnowflakeProvider(ctx context.Context, uri string) (*SnowflakeProvider, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	var node int64

	if v := u.Query().Get("node"); v != "" {

		node, err = strconv.ParseInt(v, 10, 64)

		if err != nil {
			return nil, fmt.Errorf("invalid node: %w", err)
		}
	}

	return NewSnowflakeProviderWithNode(node)
}

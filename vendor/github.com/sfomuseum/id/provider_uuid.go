package id

import (
	"context"
	"uuid"
)

func init() {
	MustRegisterProvider[string]("uuid", NewUUIDProvider)
}

// UUIDProvider is a Provider that generates version 4 (random) UUIDs as strings.
type UUIDProvider struct{}

var _ Provider[string] = (*UUIDProvider)(nil)

// NewUUIDProvider creates a UUIDProvider. It handles: uuid://
// The URI is otherwise ignored.
func NewUUIDProvider(ctx context.Context, uri string) (*UUIDProvider, error) {
	return &UUIDProvider{}, nil
}

// NewId returns a new version 4 UUID.
func (p *UUIDProvider) NewId(ctx context.Context) (string, error) {
	return uuid.NewV4().String(), nil
}

// Close is a no-op.
func (p *UUIDProvider) Close() error {
	return nil
}

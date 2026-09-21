package credential

import (
	"context"
	"errors"
	"time"
)

var (
	ErrExists   = errors.New("credential already exists")
	ErrNotFound = errors.New("credential not found")
	ErrCapacity = errors.New("credential capacity reached")
)

type Scope struct {
	TenantID string
	Protocol string
	Identity string
}

type Store interface {
	Create(context.Context, Scope, []byte, time.Duration, int) error
	Lookup(context.Context, Scope) ([]byte, error)
	Delete(context.Context, Scope) error
}

package jtt808

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/credential"
)

type memoryCredentialStore struct {
	mu      sync.Mutex
	digests map[credential.Scope][]byte
}

func newTestCodec() *Codec {
	return &Codec{
		CredentialStore:    &memoryCredentialStore{digests: make(map[credential.Scope][]byte)},
		TenantID:           "test",
		RegistrationMode:   "open",
		CredentialTTL:      time.Hour,
		CredentialCapacity: 100,
	}
}

func (s *memoryCredentialStore) Create(_ context.Context, scope credential.Scope, digest []byte, _ time.Duration, _ int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.digests[scope]; exists {
		return credential.ErrExists
	}
	s.digests[scope] = append([]byte(nil), digest...)
	return nil
}

func (s *memoryCredentialStore) Lookup(_ context.Context, scope credential.Scope) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	digest, exists := s.digests[scope]
	if !exists {
		return nil, credential.ErrNotFound
	}
	return append([]byte(nil), digest...), nil
}

func (s *memoryCredentialStore) Delete(_ context.Context, scope credential.Scope) error {
	s.mu.Lock()
	delete(s.digests, scope)
	s.mu.Unlock()
	return nil
}

func setPipeDeadline(t *testing.T, connections ...net.Conn) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for _, connection := range connections {
		if err := connection.SetDeadline(deadline); err != nil {
			t.Fatal(err)
		}
	}
}

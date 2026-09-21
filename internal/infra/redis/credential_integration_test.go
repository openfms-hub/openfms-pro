package redis

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/credential"
)

func TestCredentialRedisLifecycle(t *testing.T) {
	addr := os.Getenv("OPENFMS_TEST_CREDENTIAL_REDIS_ADDR")
	if addr == "" {
		t.Skip("set OPENFMS_TEST_CREDENTIAL_REDIS_ADDR to an isolated Redis")
	}
	client, err := New(addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	scope := credential.Scope{TenantID: fmt.Sprintf("review-%d", time.Now().UnixNano()), Protocol: "jtt808", Identity: "13900001234"}
	winner := make(chan []byte, 24)
	failures := make(chan error, 24)
	var workers sync.WaitGroup
	for i := 0; i < 24; i++ {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			digest := sha256.Sum256([]byte(fmt.Sprintf("synthetic-%d", i)))
			err := client.Create(ctx, scope, digest[:], time.Minute, 1)
			if err == nil {
				winner <- digest[:]
			} else if !errors.Is(err, credential.ErrExists) {
				failures <- err
			}
		}(i)
	}
	workers.Wait()
	close(winner)
	close(failures)
	for err := range failures {
		t.Errorf("concurrent registration: %v", err)
	}
	if len(winner) != 1 {
		t.Fatalf("successful registrations=%d, want 1", len(winner))
	}
	digest := <-winner
	stored, err := client.Lookup(ctx, scope)
	if err != nil || !bytes.Equal(stored, digest) {
		t.Fatalf("winning digest changed: err=%v", err)
	}
	other := scope
	other.Identity = "13900001235"
	if err := client.Create(ctx, other, digest, time.Minute, 1); !errors.Is(err, credential.ErrCapacity) {
		t.Fatalf("capacity enforcement: %v", err)
	}
	for _, field := range []string{"tenant", "protocol"} {
		isolated := scope
		if field == "tenant" {
			isolated.TenantID += "-other"
		} else {
			isolated.Protocol = "jtt1078"
		}
		if _, err := client.Lookup(ctx, isolated); !errors.Is(err, credential.ErrNotFound) {
			t.Fatalf("%s lookup isolation: %v", field, err)
		}
		if err := client.Create(ctx, isolated, digest, time.Minute, 1); err != nil {
			t.Fatalf("%s capacity isolation: %v", field, err)
		}
		if err := client.Delete(ctx, isolated); err != nil {
			t.Fatal(err)
		}
	}
	if err := client.Delete(ctx, scope); err != nil {
		t.Fatal(err)
	}
	if err := client.Delete(ctx, scope); !errors.Is(err, credential.ErrNotFound) {
		t.Fatalf("repeated deletion: %v", err)
	}
	if err := client.Create(ctx, other, digest, time.Second, 1); err != nil {
		t.Fatalf("deleted record did not free capacity: %v", err)
	}
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		_, err := client.Lookup(ctx, other)
		if errors.Is(err, credential.ErrNotFound) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			t.Fatal("credential did not expire")
		case <-ticker.C:
		}
	}
	if err := client.Create(ctx, scope, digest, time.Minute, 1); err != nil {
		t.Fatalf("expired record did not free capacity: %v", err)
	}
	if err := client.Delete(ctx, scope); err != nil {
		t.Fatal(err)
	}
}

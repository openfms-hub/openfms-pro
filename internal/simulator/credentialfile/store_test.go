package credentialfile

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestStorePersistsWithRestrictedPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "credentials")
	store, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := "gateway:7611|jtt808|013800001002"
	if _, err := store.Load(context.Background(), key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing Load error = %v", err)
	}
	if err := store.Store(context.Background(), key, "secret-token"); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load(context.Background(), key)
	if err != nil || got != "secret-token" {
		t.Fatalf("Load = %q, %v", got, err)
	}
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("directory mode = %v, err=%v", info.Mode().Perm(), err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %v, err=%v", entry.Name(), info.Mode().Perm(), err)
		}
	}
}

func TestStoreConcurrentWritersKeepValidRecord(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const key = "exact-host:7611|jtt808|013800001002"
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := store.Store(context.Background(), key, "token"); err != nil {
				t.Errorf("Store: %v", err)
			}
		}()
	}
	wg.Wait()
	if token, err := store.Load(context.Background(), key); err != nil || token != "token" {
		t.Fatalf("Load = %q, %v", token, err)
	}
}

func TestWaitObservesAnotherWriter(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		time.Sleep(20 * time.Millisecond)
		_ = store.Store(context.Background(), "key", "winner")
	}()
	if token, err := store.Wait(ctx, "key", time.Millisecond); err != nil || token != "winner" {
		t.Fatalf("Wait = %q, %v", token, err)
	}
}

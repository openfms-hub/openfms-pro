package credentialfile

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var ErrNotFound = errors.New("simulator credential not found")

type Store struct {
	dir string
}

type record struct {
	Key   string `json:"key"`
	Token string `json:"token"`
}

func New(dir string) (*Store, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil, errors.New("simulator credential directory is required")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create simulator credential directory: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, fmt.Errorf("secure simulator credential directory: %w", err)
	}
	return &Store{dir: dir}, nil
}

func (s *Store) Load(_ context.Context, key string) (string, error) {
	var token string
	err := s.withLock(key, false, func(path string) error {
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var saved record
		if err := json.Unmarshal(data, &saved); err != nil {
			return fmt.Errorf("decode simulator credential: %w", err)
		}
		if saved.Key != key || strings.TrimSpace(saved.Token) == "" {
			return errors.New("simulator credential record is invalid")
		}
		token = saved.Token
		return nil
	})
	return token, err
}

func (s *Store) Store(_ context.Context, key, token string) error {
	if strings.TrimSpace(token) == "" {
		return errors.New("simulator credential token is required")
	}
	return s.withLock(key, true, func(path string) error {
		data, err := json.Marshal(record{Key: key, Token: token})
		if err != nil {
			return err
		}
		tmp, err := os.CreateTemp(s.dir, ".credential-*")
		if err != nil {
			return err
		}
		tmpPath := tmp.Name()
		defer os.Remove(tmpPath)
		if err := tmp.Chmod(0o600); err != nil {
			tmp.Close()
			return err
		}
		if _, err := tmp.Write(data); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Sync(); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		if err := os.Rename(tmpPath, path); err != nil {
			return err
		}
		dir, err := os.Open(s.dir)
		if err != nil {
			return err
		}
		defer dir.Close()
		return dir.Sync()
	})
}

func (s *Store) Delete(_ context.Context, key string) error {
	return s.withLock(key, true, func(path string) error {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	})
}

func (s *Store) Wait(ctx context.Context, key string, interval time.Duration) (string, error) {
	if interval <= 0 {
		interval = 25 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		token, err := s.Load(ctx, key)
		if err == nil {
			return token, nil
		}
		if !errors.Is(err, ErrNotFound) {
			return "", err
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
		}
	}
}

func (s *Store) withLock(key string, exclusive bool, action func(string) error) error {
	if strings.TrimSpace(key) == "" {
		return errors.New("simulator credential key is required")
	}
	sum := sha256.Sum256([]byte(key))
	name := hex.EncodeToString(sum[:])
	lock, err := os.OpenFile(filepath.Join(s.dir, name+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	operation := syscall.LOCK_SH
	if exclusive {
		operation = syscall.LOCK_EX
	}
	if err := syscall.Flock(int(lock.Fd()), operation); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	return action(filepath.Join(s.dir, name+".json"))
}

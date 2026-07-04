package device

import (
	"context"
	"errors"
	"testing"

	goredis "github.com/redis/go-redis/v9"
)

type mockStatusRepo struct {
	updates []statusUpdate
	err     error
}

type statusUpdate struct {
	deviceID string
	status   string
}

func (m *mockStatusRepo) UpdateStatusByDeviceID(_ context.Context, deviceID string, status string) error {
	if m.err != nil {
		return m.err
	}
	m.updates = append(m.updates, statusUpdate{deviceID: deviceID, status: status})
	return nil
}

type failingPubSubClient struct {
	err error
}

func (f failingPubSubClient) PSubscribeVerified(context.Context, ...string) (*goredis.PubSub, error) {
	return nil, f.err
}

func TestStatusServiceHandleMessageOnline(t *testing.T) {
	repo := &mockStatusRepo{}
	svc := NewStatusService(repo, nil, nil)

	svc.handleMessage(context.Background(), []byte(`{"device_id":"DEMO-SH-001","online":true}`))

	if len(repo.updates) != 1 {
		t.Fatalf("expected 1 update, got %d", len(repo.updates))
	}
	if repo.updates[0].deviceID != "DEMO-SH-001" || repo.updates[0].status != "online" {
		t.Fatalf("unexpected update: %+v", repo.updates[0])
	}
}

func TestStatusServiceHandleMessageAcceptsPhoneDeviceID(t *testing.T) {
	repo := &mockStatusRepo{}
	svc := NewStatusService(repo, nil, nil)

	svc.handleMessage(context.Background(), []byte(`{"device_id":"13800001001","online":true}`))

	if len(repo.updates) != 1 {
		t.Fatalf("expected 1 update, got %d", len(repo.updates))
	}
	if repo.updates[0].deviceID != "13800001001" || repo.updates[0].status != "online" {
		t.Fatalf("unexpected update: %+v", repo.updates[0])
	}
}

func TestStatusServiceHandleMessageOffline(t *testing.T) {
	repo := &mockStatusRepo{}
	svc := NewStatusService(repo, nil, nil)

	svc.handleMessage(context.Background(), []byte(`{"device_id":"DEMO-SH-001","online":false}`))

	if len(repo.updates) != 1 {
		t.Fatalf("expected 1 update, got %d", len(repo.updates))
	}
	if repo.updates[0].status != "offline" {
		t.Fatalf("expected offline, got %s", repo.updates[0].status)
	}
}

func TestStatusServiceHandleMessageIgnoresInvalidPayload(t *testing.T) {
	repo := &mockStatusRepo{}
	svc := NewStatusService(repo, nil, nil)

	svc.handleMessage(context.Background(), []byte(`not-json`))
	svc.handleMessage(context.Background(), []byte(`{"online":true}`))

	if len(repo.updates) != 0 {
		t.Fatalf("expected no updates, got %d", len(repo.updates))
	}
}

func TestStatusServiceHandleMessageRepoErrorDoesNotPanic(t *testing.T) {
	repo := &mockStatusRepo{err: errors.New("db down")}
	svc := NewStatusService(repo, nil, nil)

	svc.handleMessage(context.Background(), []byte(`{"device_id":"DEMO-SH-001","online":true}`))
}

func TestStatusServiceRunReturnsSubscribeError(t *testing.T) {
	want := errors.New("redis unavailable")
	svc := NewStatusService(&mockStatusRepo{}, failingPubSubClient{err: want}, nil)

	err := svc.Run(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("expected subscribe error %v, got %v", want, err)
	}
}

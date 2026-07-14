package media

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestEmbeddedPreviewResolverResolvesRegisteredDemoJPEG(t *testing.T) {
	resolver := NewEmbeddedPreviewResolver()
	content, err := resolver.Resolve(context.Background(), &repository.MediaObject{
		ID:        uuid.New(),
		MediaType: "clip",
		Preview: repository.MediaPreviewDescriptor{
			Status:     repository.MediaPreviewAvailable,
			Kind:       repository.MediaPreviewKindImage,
			StorageRef: "demo://adas-forward-collision-preview.jpg",
		},
	})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if content.ContentType != "image/jpeg" || content.Filename != "adas-forward-collision-preview.jpg" {
		t.Fatalf("unexpected preview metadata: %#v", content)
	}
	if len(content.Data) < 1024 {
		t.Fatalf("expected a real non-empty JPEG preview, got %d bytes", len(content.Data))
	}
	if content.Data[0] != 0xff || content.Data[1] != 0xd8 {
		t.Fatalf("expected JPEG signature, got % x", content.Data[:2])
	}
}

func TestEmbeddedPreviewResolverRejectsUntrustedStorageRefs(t *testing.T) {
	resolver := NewEmbeddedPreviewResolver()
	tests := []string{
		"demo://unknown.jpg",
		"s3://private/evidence.jpg",
		"file:///etc/passwd",
		"https://example.com/evidence.jpg",
		"http://127.0.0.1/internal",
	}
	for _, ref := range tests {
		t.Run(ref, func(t *testing.T) {
			_, err := resolver.Resolve(context.Background(), &repository.MediaObject{
				ID:        uuid.New(),
				MediaType: "snapshot",
				Preview: repository.MediaPreviewDescriptor{
					Status:     repository.MediaPreviewAvailable,
					Kind:       repository.MediaPreviewKindImage,
					StorageRef: ref,
				},
			})
			if !errors.Is(err, ErrPreviewUnavailable) {
				t.Fatalf("expected ErrPreviewUnavailable for %q, got %v", ref, err)
			}
		})
	}
}

func TestEmbeddedPreviewResolverRejectsUnsupportedKinds(t *testing.T) {
	resolver := NewEmbeddedPreviewResolver()
	_, err := resolver.Resolve(context.Background(), &repository.MediaObject{
		ID:        uuid.New(),
		MediaType: "video",
		Preview: repository.MediaPreviewDescriptor{
			Status:     repository.MediaPreviewAvailable,
			Kind:       repository.MediaPreviewKindVideo,
			StorageRef: "demo://adas-forward-collision-preview.jpg",
		},
	})
	if !errors.Is(err, ErrPreviewUnsupported) {
		t.Fatalf("expected ErrPreviewUnsupported, got %v", err)
	}
}

func TestEmbeddedPreviewResolverHonorsDescriptorStatus(t *testing.T) {
	resolver := NewEmbeddedPreviewResolver()
	_, err := resolver.Resolve(context.Background(), &repository.MediaObject{
		ID:        uuid.New(),
		MediaType: "snapshot",
		Preview: repository.MediaPreviewDescriptor{
			Status: repository.MediaPreviewUnavailable,
			Kind:   repository.MediaPreviewKindNone,
		},
	})
	if !errors.Is(err, ErrPreviewUnavailable) {
		t.Fatalf("expected ErrPreviewUnavailable, got %v", err)
	}
}

package media

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/openfms-hub/open-fms/internal/service/repository"
)

var (
	ErrPreviewUnavailable = errors.New("media preview unavailable")
	ErrPreviewUnsupported = errors.New("media preview unsupported")
)

type PreviewContent struct {
	Data        []byte
	ContentType string
	Filename    string
}

type PreviewResolver interface {
	Resolve(ctx context.Context, media *repository.MediaObject) (*PreviewContent, error)
}

//go:embed demo/adas-forward-collision-preview.jpg
var demoPreviews embed.FS

type EmbeddedPreviewResolver struct{}

func NewEmbeddedPreviewResolver() PreviewResolver {
	return &EmbeddedPreviewResolver{}
}

func (r *EmbeddedPreviewResolver) Resolve(_ context.Context, media *repository.MediaObject) (*PreviewContent, error) {
	if media == nil || media.Preview.Status != repository.MediaPreviewAvailable {
		return nil, ErrPreviewUnavailable
	}
	if media.Preview.Kind != repository.MediaPreviewKindImage {
		return nil, ErrPreviewUnsupported
	}
	if media.Preview.StorageRef != "demo://adas-forward-collision-preview.jpg" {
		return nil, ErrPreviewUnavailable
	}
	data, err := demoPreviews.ReadFile("demo/adas-forward-collision-preview.jpg")
	if err != nil {
		return nil, fmt.Errorf("read embedded media preview: %w", err)
	}
	return &PreviewContent{
		Data:        data,
		ContentType: "image/jpeg",
		Filename:    "adas-forward-collision-preview.jpg",
	}, nil
}

var _ PreviewResolver = (*EmbeddedPreviewResolver)(nil)

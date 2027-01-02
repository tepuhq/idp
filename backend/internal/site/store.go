package site

import (
	"context"
)

type Store interface {
	Inspect(ctx context.Context, bucket string) (Inspection, error)
	CreateBucket(ctx context.Context, bucket string) error
	UploadIndex(ctx context.Context, bucket string, page []byte) error
	EnableWebsite(ctx context.Context, bucket string) error
	DeleteFiles(ctx context.Context, bucket string) error
	DeleteBucket(ctx context.Context, bucket string) error
	// WebsiteURL returns the address of the website. It makes no request.
	WebsiteURL(bucket string) string
}

type Inspection struct {
	Exists         bool
	Managed        bool
	HasIndex       bool
	WebsiteEnabled bool
}

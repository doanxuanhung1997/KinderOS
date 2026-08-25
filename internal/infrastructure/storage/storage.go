// Package storage abstracts object storage (GCS / S3-compatible) behind an
// interface so the media flow (signed upload URL -> client upload -> confirm)
// stays provider-agnostic (08-system-design.md §8). Parent photos are private;
// access is via signed URLs, never public (review gap R12).
package storage

import "context"

// Storage is the object-storage port. Implementations live alongside this file.
type Storage interface {
	// SignedUploadURL returns a time-limited URL the client uploads directly to.
	SignedUploadURL(ctx context.Context, key string) (url string, err error)
	// SignedDownloadURL returns a time-limited read URL for private media.
	SignedDownloadURL(ctx context.Context, key string) (url string, err error)
}

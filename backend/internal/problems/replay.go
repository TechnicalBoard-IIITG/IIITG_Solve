package problems

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
)

var replayWriters = sync.Pool{New: func() any { return gzip.NewWriter(io.Discard) }}

func (s *Store) PutReplay(ctx context.Context, key string, data []byte) error {
	var buf bytes.Buffer
	zip := replayWriters.Get().(*gzip.Writer)
	zip.Reset(&buf)
	if _, err := zip.Write(data); err != nil {
		return err
	}
	if err := zip.Close(); err != nil {
		return err
	}
	zip.Reset(io.Discard)
	replayWriters.Put(zip)
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	_, err := s.client.PutObject(ctx, s.bucket, key, &buf, int64(buf.Len()), minio.PutObjectOptions{ContentType: "application/gzip", DisableMultipart: true})
	return err
}

// OpenReplay opens a stored gzip object using the caller's playback deadline.
func (s *Store) OpenReplay(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
}

// DeleteReplay removes every object version under the session prefix,
// including unreferenced objects left by failed database commits.
func (s *Store) DeleteReplay(ctx context.Context, sessionID string) error {
	options := minio.ListObjectsOptions{Prefix: "replay/" + sessionID + "/", Recursive: true, WithVersions: true}
	// List again after deletion to catch versions skipped when the listing
	// changed during pagination.
	for {
		found := false
		for object := range s.client.ListObjectsIter(ctx, s.bucket, options) {
			if object.Err != nil {
				return object.Err
			}
			found = true
			err := s.client.RemoveObject(ctx, s.bucket, object.Key, minio.RemoveObjectOptions{VersionID: object.VersionID})
			if err != nil {
				return err
			}
		}
		if !found {
			return ctx.Err()
		}
	}
}

package problems

import (
	"bytes"
	"compress/gzip"
	"context"
	"github.com/minio/minio-go/v7"
	"time"
)

func (s *Store) PutReplay(ctx context.Context, key string, data []byte) error {
	var buf bytes.Buffer
	zip := gzip.NewWriter(&buf)
	if _, err := zip.Write(data); err != nil {
		return err
	}
	if err := zip.Close(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	_, err := s.client.PutObject(ctx, s.bucket, key, &buf, int64(buf.Len()), minio.PutObjectOptions{ContentType: "application/gzip", DisableMultipart: true})
	return err
}

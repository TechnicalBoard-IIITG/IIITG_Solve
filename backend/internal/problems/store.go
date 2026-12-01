package problems

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Store struct {
	client *minio.Client
	bucket string
}

func NewStore(endpoint, bucket, key, secret string, tls bool) (*Store, error) {
	client, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(key, secret, ""), Secure: tls, Region: "us-east-1", BucketLookup: minio.BucketLookupPath})
	if err != nil {
		return nil, err
	}
	return &Store{client: client, bucket: bucket}, nil
}
func checksum(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func key(digest string) string    { return "problems/sha256/" + digest + ".json" }

func (s *Store) Put(ctx context.Context, data []byte) (string, error) {
	if len(data) > MaxPackage {
		return "", errors.New("package too large")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	digest := checksum(data)
	_, err := s.client.PutObject(ctx, s.bucket, key(digest), bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{ContentType: "application/json", DisableMultipart: true})
	return digest, err
}
func (s *Store) Get(ctx context.Context, digest string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	obj, err := s.client.GetObject(ctx, s.bucket, key(digest), minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()
	data, err := io.ReadAll(io.LimitReader(obj, MaxPackage+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxPackage || checksum(data) != digest {
		return nil, errors.New("private package integrity check failed")
	}
	return data, nil
}

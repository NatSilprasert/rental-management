// Package s3 keeps uploaded files in an S3-compatible bucket, such as
// Cloudflare R2. Browsers upload with presigned URLs (the
// bucket's CORS policy must allow PUT from the web app) and read from the
// bucket's public URL.
package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"rental-management/backend/internal/platform/storage"
)

type Config struct {
	Endpoint        string // e.g. https://<account>.r2.cloudflarestorage.com
	Region          string // "auto" for R2
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	PublicURL       string // e.g. https://pub-xxxx.r2.dev or a custom domain
}

type Storage struct {
	client    *s3.Client
	bucket    string
	publicURL string
}

func New(cfg Config) (*Storage, error) {
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" || cfg.PublicURL == "" {
		return nil, fmt.Errorf("photo storage isn't set up: STORAGE_S3_ENDPOINT, STORAGE_S3_BUCKET, " +
			"STORAGE_S3_ACCESS_KEY_ID, STORAGE_S3_SECRET_ACCESS_KEY and STORAGE_S3_PUBLIC_URL are all required")
	}
	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(cfg.Endpoint),
		Region:       cfg.Region,
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		UsePathStyle: true,
	})
	return &Storage{client: client, bucket: cfg.Bucket, publicURL: strings.TrimRight(cfg.PublicURL, "/")}, nil
}

// PresignPut signs the type and the exact size, so the URL accepts nothing else.
func (s *Storage) PresignPut(ctx context.Context, key, contentType string, size int64, ttl time.Duration) (storage.Upload, error) {
	req, err := s3.NewPresignClient(s.client).PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return storage.Upload{}, fmt.Errorf("s3 presign %s: %w", key, err)
	}
	headers := map[string]string{}
	for name, values := range req.SignedHeader {
		// The browser sets these two itself and refuses to have them set for it.
		if n := http.CanonicalHeaderKey(name); n != "Host" && n != "Content-Length" && len(values) > 0 {
			headers[n] = values[0]
		}
	}
	return storage.Upload{URL: req.URL, Headers: headers}, nil
}

func (s *Storage) Stat(ctx context.Context, key string) (storage.Object, error) {
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if err != nil {
		return storage.Object{}, mapError("head", key, err)
	}
	return storage.Object{Size: aws.ToInt64(out.ContentLength), Version: aws.ToString(out.ETag)}, nil
}

// ReadStart returns up to the first n bytes of a file.
func (s *Storage) ReadStart(ctx context.Context, key string, n int) ([]byte, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(key), Range: aws.String(fmt.Sprintf("bytes=0-%d", n-1)),
	})
	if err != nil {
		return nil, mapError("get", key, err)
	}
	defer out.Body.Close()
	b, err := io.ReadAll(io.LimitReader(out.Body, int64(n)))
	if err != nil {
		return nil, fmt.Errorf("s3 read %s: %w", key, err)
	}
	return b, nil
}

// Publish copies one file to another key, provided it's still at version.
func (s *Storage) Publish(ctx context.Context, from, to, contentType, version string) error {
	_, err := s.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(to),
		// Keys are letters, digits, "-", "." and "/", which need no escaping.
		CopySource:        aws.String(s.bucket + "/" + from),
		CopySourceIfMatch: aws.String(version),
		MetadataDirective: types.MetadataDirectiveReplace,
		ContentType:       aws.String(contentType),
		// Published keys are never reused, so browsers may keep files forever.
		CacheControl: aws.String("public, max-age=31536000, immutable"),
	})
	if err != nil {
		return mapError("copy", from, err)
	}
	return nil
}

func (s *Storage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if err != nil {
		return fmt.Errorf("s3 delete %s: %w", key, err)
	}
	return nil
}

func (s *Storage) URL(key string) string { return s.publicURL + "/" + key }

func mapError(op, key string, err error) error {
	var api smithy.APIError
	if errors.As(err, &api) {
		switch api.ErrorCode() {
		case "NotFound", "NoSuchKey":
			return storage.ErrNotFound
		case "PreconditionFailed":
			return storage.ErrChanged
		}
	}
	return fmt.Errorf("s3 %s %s: %w", op, key, err)
}

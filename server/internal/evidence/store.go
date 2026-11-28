package evidence

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const MaxImageBytes = 2 << 20 // 2 MiB

// Store uploads service evidence images to S3-compatible object storage.
type Store struct {
	client    *s3.Client
	bucket    string
	publicBase string
}

// NewFromEnv builds an evidence store when EVIDENCE_S3_BUCKET is set.
// Returns nil when cloud storage is not configured (notes-only records still work).
func NewFromEnv(ctx context.Context) (*Store, error) {
	bucket := strings.TrimSpace(os.Getenv("EVIDENCE_S3_BUCKET"))
	if bucket == "" {
		return nil, nil
	}
	region := strings.TrimSpace(os.Getenv("EVIDENCE_S3_REGION"))
	if region == "" {
		region = "ap-south-1"
	}
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("evidence aws config: %w", err)
	}
	opts := []func(*s3.Options){}
	if endpoint := strings.TrimSpace(os.Getenv("EVIDENCE_S3_ENDPOINT")); endpoint != "" {
		opts = append(opts, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		})
	}
	return &Store{
		client:     s3.NewFromConfig(cfg, opts...),
		bucket:     bucket,
		publicBase: strings.TrimRight(strings.TrimSpace(os.Getenv("EVIDENCE_PUBLIC_BASE_URL")), "/"),
	}, nil
}

func (s *Store) Enabled() bool { return s != nil && s.client != nil && s.bucket != "" }

// Put uploads body under key and returns the public URL recorded in MongoDB.
func (s *Store) Put(ctx context.Context, key, contentType string, body io.Reader) (string, error) {
	if !s.Enabled() {
		return "", fmt.Errorf("evidence storage is not configured")
	}
	if contentType == "" {
		contentType = "image/jpeg"
	}
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", err
	}
	if s.publicBase != "" {
		return s.publicBase + "/" + strings.TrimLeft(key, "/"), nil
	}
	return fmt.Sprintf("https://%s.s3.amazonaws.com/%s", s.bucket, key), nil
}

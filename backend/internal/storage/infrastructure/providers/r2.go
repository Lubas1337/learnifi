package providers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gabriel-vasile/mimetype"

	"lubax.net/internal/config"
	"lubax.net/internal/storage/domain/entities"
)

// R2Storage реализует FileStorage для Cloudflare R2 через aws-sdk-go-v2.
type R2Storage struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
	logger  *slog.Logger
}

// NewR2Storage создаёт R2Storage из конфигурации.
func NewR2Storage(ctx context.Context, cfg config.StorageConfig, logger *slog.Logger) (*R2Storage, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		),
		awsconfig.WithRegion(cfg.Region),
	)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	endpoint := fmt.Sprintf("https://%s", cfg.Endpoint)
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})

	return &R2Storage{
		client:  client,
		presign: s3.NewPresignClient(client),
		bucket:  cfg.Bucket,
		logger:  logger,
	}, nil
}

func (s *R2Storage) Upload(ctx context.Context, input entities.UploadInput) (*entities.UploadOutput, error) {
	contentType := input.ContentType
	var body io.Reader = input.Body

	if contentType == "" {
		detected, wrapped, err := detectContentType(input.Body)
		if err != nil {
			return nil, fmt.Errorf("detect content type: %w", err)
		}
		contentType = detected
		body = wrapped
	}

	putInput := &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(input.Key),
		Body:        body,
		ContentType: aws.String(contentType),
	}

	if input.Size > 0 {
		putInput.ContentLength = aws.Int64(input.Size)
	}

	if len(input.Metadata) > 0 {
		putInput.Metadata = input.Metadata
	}

	result, err := s.client.PutObject(ctx, putInput)
	if err != nil {
		return nil, mapS3Error(err)
	}

	etag := ""
	if result.ETag != nil {
		etag = *result.ETag
	}

	return &entities.UploadOutput{
		Key:  input.Key,
		ETag: etag,
		Size: input.Size,
	}, nil
}

func (s *R2Storage) PresignUpload(ctx context.Context, key string, contentType string, expires time.Duration) (*entities.PresignResult, error) {
	req, err := s.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(expires))
	if err != nil {
		return nil, mapS3Error(err)
	}

	return &entities.PresignResult{
		URL:       req.URL,
		ExpiresAt: time.Now().Add(expires),
	}, nil
}

func (s *R2Storage) PresignDownload(ctx context.Context, key string, expires time.Duration) (*entities.PresignResult, error) {
	req, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expires))
	if err != nil {
		return nil, mapS3Error(err)
	}

	return &entities.PresignResult{
		URL:       req.URL,
		ExpiresAt: time.Now().Add(expires),
	}, nil
}

func (s *R2Storage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return mapS3Error(err)
	}
	return nil
}

func (s *R2Storage) DeleteMany(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	objects := make([]types.ObjectIdentifier, len(keys))
	for i, k := range keys {
		objects[i] = types.ObjectIdentifier{Key: aws.String(k)}
	}

	_, err := s.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
		Bucket: aws.String(s.bucket),
		Delete: &types.Delete{
			Objects: objects,
			Quiet:   aws.Bool(true),
		},
	})
	if err != nil {
		return mapS3Error(err)
	}
	return nil
}

func (s *R2Storage) Stat(ctx context.Context, key string) (*entities.FileInfo, error) {
	result, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, mapS3Error(err)
	}

	info := &entities.FileInfo{
		Key:  key,
		Size: aws.ToInt64(result.ContentLength),
		ETag: aws.ToString(result.ETag),
	}
	if result.ContentType != nil {
		info.ContentType = *result.ContentType
	}
	if result.LastModified != nil {
		info.LastModified = *result.LastModified
	}
	return info, nil
}

func (s *R2Storage) List(ctx context.Context, prefix string, limit int32) ([]entities.FileInfo, error) {
	input := &s3.ListObjectsV2Input{
		Bucket:  aws.String(s.bucket),
		Prefix:  aws.String(prefix),
		MaxKeys: aws.Int32(limit),
	}

	result, err := s.client.ListObjectsV2(ctx, input)
	if err != nil {
		return nil, mapS3Error(err)
	}

	files := make([]entities.FileInfo, 0, len(result.Contents))
	for _, obj := range result.Contents {
		info := entities.FileInfo{
			Key:  aws.ToString(obj.Key),
			Size: aws.ToInt64(obj.Size),
			ETag: aws.ToString(obj.ETag),
		}
		if obj.LastModified != nil {
			info.LastModified = *obj.LastModified
		}
		files = append(files, info)
	}
	return files, nil
}

const sniffSize = 512

func detectContentType(r io.Reader) (string, io.Reader, error) {
	buf := make([]byte, sniffSize)
	n, err := io.ReadAtLeast(r, buf, 1)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", nil, fmt.Errorf("read header bytes: %w", err)
	}

	mtype := mimetype.Detect(buf[:n])
	combined := io.MultiReader(bytes.NewReader(buf[:n]), r)
	return mtype.String(), combined, nil
}

func mapS3Error(err error) error {
	if err == nil {
		return nil
	}

	var noSuchKey *types.NoSuchKey
	if errors.As(err, &noSuchKey) {
		return fmt.Errorf("%w: %s", entities.ErrFileNotFound, err)
	}

	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return fmt.Errorf("%w: %s", entities.ErrFileNotFound, err)
	}

	var noSuchBucket *types.NoSuchBucket
	if errors.As(err, &noSuchBucket) {
		return fmt.Errorf("%w: %s", entities.ErrStorageUnavailable, err)
	}

	return fmt.Errorf("storage operation: %w", err)
}

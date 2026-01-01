package service

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.opentelemetry.io/otel/trace"
)

type S3Service struct {
	client   *s3.Client
	uploader *manager.Uploader
	bucket   string
	tracer   trace.Tracer
}

func NewS3Service(region, bucket, accessKey, secretKey, endpoint string, tracer trace.Tracer) (*S3Service, error) {
	// Create credentials provider
	credProvider := credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")

	// Create S3 client
	cfg := aws.Config{
		Region:      region,
		Credentials: credProvider,
	}

	// If endpoint is provided (e.g., for LocalStack), use custom endpoint resolver
	if endpoint != "" {
		cfg.BaseEndpoint = aws.String(endpoint)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		// For LocalStack, we need to use path-style addressing
		if endpoint != "" {
			o.UsePathStyle = true
		}
	})
	uploader := manager.NewUploader(client)

	return &S3Service{
		client:   client,
		uploader: uploader,
		bucket:   bucket,
		tracer:   tracer,
	}, nil
}

// Upload uploads a PDF to S3
func (s *S3Service) Upload(ctx context.Context, pdfBuffer []byte, filename string) (string, error) {
	ctx, span := s.tracer.Start(ctx, "S3Upload")
	defer span.End()

	traceID := span.SpanContext().TraceID().String()
	slog.InfoContext(ctx, "Starting S3 upload", slog.String("trace_id", traceID), slog.String("filename", filename), slog.Int("size_bytes", len(pdfBuffer)))

	result, err := s.uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(filename),
		Body:        bytes.NewReader(pdfBuffer),
		ContentType: aws.String("application/pdf"),
	})

	if err != nil {
		slog.ErrorContext(ctx, "S3 upload failed", slog.String("trace_id", traceID), slog.String("error", err.Error()))
		return "", fmt.Errorf("failed to upload to S3: %w", err)
	}

	location := result.Location
	slog.InfoContext(ctx, "S3 upload successful", slog.String("trace_id", traceID), slog.String("location", location))

	return location, nil
}

// GetPresignedURL generates a presigned URL for downloading the file (30 days expiry)
func (s *S3Service) GetPresignedURL(ctx context.Context, filename string) (string, error) {
	ctx, span := s.tracer.Start(ctx, "GetPresignedURL")
	defer span.End()

	traceID := span.SpanContext().TraceID().String()
	slog.InfoContext(ctx, "Generating presigned URL", slog.String("trace_id", traceID), slog.String("filename", filename))

	// Use a presigner from S3 client
	presigner := s3.NewPresignClient(s.client)

	presignResult, err := presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(filename),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = time.Duration(30 * 24 * time.Hour) // 30 days
	})

	if err != nil {
		slog.ErrorContext(ctx, "Failed to generate presigned URL", slog.String("trace_id", traceID), slog.String("error", err.Error()))
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	url := presignResult.URL
	slog.InfoContext(ctx, "Presigned URL generated", slog.String("trace_id", traceID), slog.String("url", url))

	return url, nil
}

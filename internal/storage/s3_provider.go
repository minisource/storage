package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3Provider implements the Provider interface for S3-compatible storage
type S3Provider struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucket        string
	publicURL     string
	endpoint      string
}

// NewS3Provider creates a new S3 provider
func NewS3Provider(cfg ProviderConfig) (*S3Provider, error) {
	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		if cfg.Endpoint != "" {
			return aws.Endpoint{
				URL:               cfg.Endpoint,
				SigningRegion:     cfg.Region,
				HostnameImmutable: cfg.UsePathStyle,
			}, nil
		}
		return aws.Endpoint{}, &aws.EndpointNotFoundError{}
	})

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(cfg.Region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.AccessKeyID,
			cfg.SecretAccessKey,
			"",
		)),
		awsconfig.WithEndpointResolverWithOptions(customResolver),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = cfg.UsePathStyle
	})

	presignClient := s3.NewPresignClient(client)

	return &S3Provider{
		client:        client,
		presignClient: presignClient,
		bucket:        cfg.Bucket,
		publicURL:     cfg.PublicURL,
		endpoint:      cfg.Endpoint,
	}, nil
}

// Upload uploads a file to S3
func (p *S3Provider) Upload(ctx context.Context, key string, reader io.Reader, contentType string, size int64) error {
	_, err := p.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(p.bucket),
		Key:           aws.String(key),
		Body:          reader,
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	})
	return err
}

// UploadMultipart initiates a multipart upload
func (p *S3Provider) UploadMultipart(ctx context.Context, key string, contentType string) (string, error) {
	result, err := p.client.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{
		Bucket:      aws.String(p.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", err
	}
	return *result.UploadId, nil
}

// UploadPart uploads a part of a multipart upload
func (p *S3Provider) UploadPart(ctx context.Context, key string, uploadID string, partNumber int, reader io.Reader, size int64) (string, error) {
	result, err := p.client.UploadPart(ctx, &s3.UploadPartInput{
		Bucket:        aws.String(p.bucket),
		Key:           aws.String(key),
		UploadId:      aws.String(uploadID),
		PartNumber:    aws.Int32(int32(partNumber)),
		Body:          reader,
		ContentLength: aws.Int64(size),
	})
	if err != nil {
		return "", err
	}
	return *result.ETag, nil
}

// CompleteMultipart completes a multipart upload
func (p *S3Provider) CompleteMultipart(ctx context.Context, key string, uploadID string, parts []CompletedPart) error {
	s3Parts := make([]types.CompletedPart, len(parts))
	for i, part := range parts {
		s3Parts[i] = types.CompletedPart{
			PartNumber: aws.Int32(int32(part.PartNumber)),
			ETag:       aws.String(part.ETag),
		}
	}

	_, err := p.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(p.bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
		MultipartUpload: &types.CompletedMultipartUpload{
			Parts: s3Parts,
		},
	})
	return err
}

// AbortMultipart aborts a multipart upload
func (p *S3Provider) AbortMultipart(ctx context.Context, key string, uploadID string) error {
	_, err := p.client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
		Bucket:   aws.String(p.bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
	})
	return err
}

// Download downloads a file from S3
func (p *S3Provider) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	result, err := p.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	return result.Body, nil
}

// DownloadRange downloads a range of bytes from a file
func (p *S3Provider) DownloadRange(ctx context.Context, key string, start, end int64) (io.ReadCloser, error) {
	rangeStr := fmt.Sprintf("bytes=%d-%d", start, end)
	result, err := p.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
		Range:  aws.String(rangeStr),
	})
	if err != nil {
		return nil, err
	}
	return result.Body, nil
}

// Delete deletes a file from S3
func (p *S3Provider) Delete(ctx context.Context, key string) error {
	_, err := p.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	})
	return err
}

// Exists checks if a file exists in S3
func (p *S3Provider) Exists(ctx context.Context, key string) (bool, error) {
	_, err := p.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		// Check if it's a "not found" error
		return false, nil
	}
	return true, nil
}

// GetURL returns a URL for accessing the file
func (p *S3Provider) GetURL(ctx context.Context, key string) (string, error) {
	if p.publicURL != "" {
		return fmt.Sprintf("%s/%s", p.publicURL, key), nil
	}
	return p.GetSignedURL(ctx, key, 1*time.Hour)
}

// GetSignedURL returns a signed URL with expiration
func (p *S3Provider) GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	presignResult, err := p.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expires))
	if err != nil {
		return "", err
	}
	return presignResult.URL, nil
}

// Copy copies a file within S3
func (p *S3Provider) Copy(ctx context.Context, srcKey, dstKey string) error {
	copySource := url.PathEscape(fmt.Sprintf("%s/%s", p.bucket, srcKey))
	_, err := p.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(p.bucket),
		CopySource: aws.String(copySource),
		Key:        aws.String(dstKey),
	})
	return err
}

// GetMetadata retrieves file metadata from S3
func (p *S3Provider) GetMetadata(ctx context.Context, key string) (*ObjectMetadata, error) {
	result, err := p.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}

	metadata := &ObjectMetadata{
		ContentLength: *result.ContentLength,
		LastModified:  *result.LastModified,
		Metadata:      result.Metadata,
	}

	if result.ContentType != nil {
		metadata.ContentType = *result.ContentType
	}
	if result.ETag != nil {
		metadata.ETag = *result.ETag
	}

	return metadata, nil
}

// List lists objects with a prefix in S3
func (p *S3Provider) List(ctx context.Context, prefix string, maxKeys int) ([]ObjectInfo, error) {
	input := &s3.ListObjectsV2Input{
		Bucket:  aws.String(p.bucket),
		Prefix:  aws.String(prefix),
		MaxKeys: aws.Int32(int32(maxKeys)),
	}

	result, err := p.client.ListObjectsV2(ctx, input)
	if err != nil {
		return nil, err
	}

	objects := make([]ObjectInfo, len(result.Contents))
	for i, obj := range result.Contents {
		objects[i] = ObjectInfo{
			Key:          *obj.Key,
			Size:         *obj.Size,
			LastModified: *obj.LastModified,
		}
		if obj.ETag != nil {
			objects[i].ETag = *obj.ETag
		}
	}

	return objects, nil
}

// Type returns the provider type
func (p *S3Provider) Type() string {
	return "s3"
}

// HealthCheck checks if S3 is accessible
func (p *S3Provider) HealthCheck(ctx context.Context) error {
	_, err := p.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(p.bucket),
	})
	return err
}

package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/teelyjc/classlab/internal/config"
)

type S3Storage struct {
	cfg    *config.MinIOConfig
	client *s3.Client
}

type File struct {
	ContentType string
	Body        io.ReadCloser
	Size        int64
}

func NewS3(cfg *config.MinIOConfig) (*S3Storage, error) {
	awsConfig, err := awsconfig.LoadDefaultConfig(
		context.Background(),
		awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.AccessKey,
			cfg.SecretKey,
			"",
		)),
		awsconfig.WithEndpointResolverWithOptions(
			aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{
						URL: cfg.Endpoint,
					}, nil
				},
			),
		),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(awsConfig, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	return &S3Storage{
		client: client,
		cfg:    cfg,
	}, nil
}

func (p *S3Storage) Upload(content io.Reader, path string, filename string) error {
	bucket := p.cfg.Bucket
	key := fmt.Sprintf("%s/%s", path, filename)

	if p.client != nil {
		if _, err := p.client.PutObject(context.Background(), &s3.PutObjectInput{
			Body:   content,
			Bucket: &bucket,
			Key:    &key,
		}); err != nil {
			return fmt.Errorf("cannot upload file to storage, %w", err)
		}
	}

	return nil
}

func (p *S3Storage) Get(key string) (*s3.GetObjectOutput, error) {
	bucket := p.cfg.Bucket
	opt, err := p.client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get file from storage, %w", err)
	}

	return opt, nil
}

func (p *S3Storage) GetObjectWithRange(key string, rangeHeader string) (*s3.GetObjectOutput, error) {
	bucket := p.cfg.Bucket
	opt, err := p.client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
		Range:  &rangeHeader,
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get file from storage, %w", err)
	}

	return opt, nil
}

func (p *S3Storage) GetObjectInfo(key string) (*s3.HeadObjectOutput, error) {
	bucket := p.cfg.Bucket
	head, err := p.client.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: &bucket,
		Key:    &key,
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get object info from storage, %w", err)
	}

	return head, nil
}

func (p *S3Storage) Delete(url string) error {
	bucket := p.cfg.Bucket
	_, err := p.client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: &bucket,
		Key:    &url,
	})
	if err != nil {
		return fmt.Errorf("cannot delete file from storage, %w", err)
	}
	return nil
}

func (p *S3Storage) GetClient() *s3.Client {
	return p.client
}

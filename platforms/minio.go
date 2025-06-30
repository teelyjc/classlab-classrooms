package platforms

import (
	"context"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/teelyjc/classlab-students-platform/internal/config"
	"go.uber.org/zap"
)

type Storage struct {
	fs  *minio.Client
	cfg *config.MinIOConfig
}

func NewStorage(cfg *config.MinIOConfig) (*Storage, error) {
	fs, err := minio.New(
		cfg.EndPoint,
		&minio.Options{
			Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
			Secure: false,
		})
	if err != nil {
		return nil, err
	}

	return &Storage{
		fs:  fs,
		cfg: cfg,
	}, nil
}

func (p *Storage) MakeBucket() {
	if err := p.fs.MakeBucket(context.Background(), p.cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
		zap.S().Error("cannot create bucket", zap.Error(err))
	}
}

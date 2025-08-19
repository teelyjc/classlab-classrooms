package submissions

import (
	"fmt"
	"io"

	"github.com/teelyjc/classlab/internal/storage"
	"go.uber.org/zap"
)

type SubmissionService struct {
	storage              *storage.S3Storage
	submissionRepository *SubmissionRepository
}

func NewService(
	storage *storage.S3Storage,
	submissionRepository *SubmissionRepository,
) *SubmissionService {
	return &SubmissionService{
		storage:              storage,
		submissionRepository: submissionRepository,
	}
}

func (u *SubmissionService) UploadSubmission(classroomId int, assignmentId int, filename string, body io.Reader) error {
	endpoint := fmt.Sprintf("classrooms/%d/assignments/%d/submissions/", classroomId, assignmentId)
	if err := u.storage.Upload(body, endpoint, filename); err != nil {
		zap.S().Error("cannot upload file to s3 storage", zap.Error(err))
	}
	return nil
}

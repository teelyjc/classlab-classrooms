package submissions

import (
	"fmt"
	"io"
	"time"

	"github.com/teelyjc/classlab/internal/generators"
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

func (u *SubmissionService) UploadSubmission(
	userId string,
	classroomId int,
	assignmentId int,
	filename string,
	body io.Reader,
) error {
	endpoint := fmt.Sprintf("classrooms/%d/assignments/%d/submissions/", classroomId, assignmentId)

	submission := &Submission{
		Id:           generators.GetIntId(),
		UserId:       userId,
		ClassroomId:  classroomId,
		AssignmentId: assignmentId,
		Path:         endpoint + filename,
		CreatedAt:    time.Now(),
	}

	if err := u.submissionRepository.Create(submission); err != nil {
		return err
	}

	if err := u.storage.Upload(body, endpoint, filename); err != nil {
		zap.S().Error("cannot upload file to s3 storage", zap.Error(err))
	}
	return nil
}

func (s *SubmissionService) List(classroomId int, assignmentId int) (*[]SubmissionInfo, error) {
	submissions, err := s.submissionRepository.List(classroomId, assignmentId)
	if err != nil {
		zap.S().Error("error while listing submission", zap.Error(err))
		return submissions, err
	}

	return submissions, nil
}

func (s *SubmissionService) GetSubmissionAsFile(submissionId int, assignmentId int, classroomId int) (io.ReadCloser, error) {
	submission, err := s.submissionRepository.Get(submissionId, assignmentId, classroomId)
	if err != nil {
		return nil, err
	}
	object, err := s.storage.Get(submission.Path)
	if err != nil {
		return nil, err
	}
	return object.Body, nil
}

func (s *SubmissionService) GetSubmissionInfo(submissionId int) {}

package lessons

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/teelyjc/classlab/internal/generators"
	"github.com/teelyjc/classlab/internal/storage"
	"go.uber.org/zap"
)

type LessonService struct {
	storage          *storage.S3Storage
	lessonRepository *LessonRepository
}

func NewService(storage *storage.S3Storage, lessonRepository *LessonRepository) *LessonService {
	return &LessonService{
		storage:          storage,
		lessonRepository: lessonRepository,
	}
}

// retrieve info
func (s *LessonService) GetStreamInfo(key string) (*Metadata, error) {
	objectInfo, err := s.storage.GetObjectInfo(key)
	if err != nil {
		return nil, err
	}

	return &Metadata{
		ContentLength: *objectInfo.ContentLength,
		ContentType:   *objectInfo.ContentType,
	}, nil
}

// Stream function
func (s *LessonService) StreamRange(rangeHeader string, key string) (io.ReadCloser, string, error) {
	object, err := s.storage.GetObjectWithRange(key, rangeHeader)
	if err != nil {
		return nil, "0", err
	}

	return object.Body, *object.ContentRange, nil
}

func (s *LessonService) SendPdf(classroomId string, documentId string) (io.ReadCloser, error) {
	lesson, err := s.lessonRepository.Get(classroomId, documentId, TypeDocument)
	if err != nil {
		return nil, err
	}
	object, err := s.storage.Get(lesson.SourceKey)
	if err != nil {
		return nil, err
	}
	return object.Body, nil
}

func (s *LessonService) Get(classroomId string, lessonId string) (*Lesson, error) {
	lesson, err := s.lessonRepository.Get(classroomId, lessonId, TypeVideo)
	if err != nil {
		return nil, err
	}
	return lesson, nil
}

func (c *LessonService) DeleteLessonById(lessonId string, classroomId string) error {
	zap.S().Info(lessonId, " - ", classroomId)
	if err := c.lessonRepository.Delete(lessonId, classroomId); err != nil {
		return err
	}
	return nil
}

func (s *LessonService) GetStreamKeyFromLessonId(classroomId string, lessonId string) (string, error) {
	lesson, err := s.lessonRepository.Get(classroomId, lessonId, TypeVideo)
	if err != nil {
		return "", err
	}
	return lesson.SourceKey, nil
}

func (s *LessonService) Upload(content io.ReadCloser, metadata *LessonMetadata) error {
	path := fmt.Sprintf("/classrooms/%s/lessons", metadata.ClassroomId)
	currentTimestamp := time.Now()

	extensionName := filepath.Ext(metadata.Filename)

	id := generators.GetShortId()
	filename := id + "." + strings.ReplaceAll(metadata.Title, " ", "-") + extensionName

	lesson := &Lesson{
		Id:          id,
		Title:       metadata.Title,
		ClassroomId: metadata.ClassroomId,
		Description: metadata.Description,
		CreatedAt:   currentTimestamp,
		UpdatedAt:   currentTimestamp,
		SourceKey:   path + "/" + filename,
		Type:        TypeVideo,
	}

	if err := s.storage.Upload(content, path, filename); err != nil {
		return err
	} else {
		if err := s.lessonRepository.Create(lesson); err != nil {
			return err
		}
	}
	return nil
}

func (s *LessonService) UploadDocument(content io.ReadCloser, metadata *LessonMetadata) error {
	path := fmt.Sprintf("/classrooms/%s/documents", metadata.ClassroomId)
	currentTimestamp := time.Now()
	id := generators.GetShortId()

	filename := fmt.Sprintf("/%s.%s.pdf", id, strings.ReplaceAll(metadata.Title, " ", "-"))
	if err := s.storage.Upload(content, path, filename); err != nil {
		return err
	} else {
		if err := s.lessonRepository.Create(&Lesson{
			Id:          id,
			Title:       metadata.Title,
			Description: metadata.Description,
			ClassroomId: metadata.ClassroomId,
			CreatedAt:   currentTimestamp,
			UpdatedAt:   currentTimestamp,
			Type:        TypeDocument,
			SourceKey:   path + filename,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *LessonService) List(classroomId string) (*[]Lesson, error) {
	lessons, err := s.lessonRepository.List(classroomId, TypeVideo)
	if err != nil {
		return nil, err
	}
	return lessons, nil
}

func (s *LessonService) ListDocument(classroomId string) (*[]Lesson, error) {
	lessons, err := s.lessonRepository.List(classroomId, TypeDocument)
	if err != nil {
		return nil, err
	}
	return lessons, nil
}

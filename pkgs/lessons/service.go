package lessons

import "github.com/teelyjc/classlab/internal/storage"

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

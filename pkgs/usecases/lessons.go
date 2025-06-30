package usecases

import "github.com/teelyjc/classlab-students-platform/pkgs/domains"

type lessonUsecases struct {
	lessonRepository domains.LessonRepository
}

func NewLessonUsecases(lessonRepository domains.LessonRepository) domains.LessonUsecases {
	return &lessonUsecases{
		lessonRepository: lessonRepository,
	}
}

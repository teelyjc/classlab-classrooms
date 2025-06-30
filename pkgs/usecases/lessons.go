package usecases

import "github.com/teelyjc/classlab-students-platform/pkgs/domains"

type lessonUsecases struct{}

func NewLessonUsecases() domains.LessonUsecases {
	return &lessonUsecases{}
}

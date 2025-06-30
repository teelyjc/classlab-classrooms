package repositories

import (
	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/platforms"
)

type lessonRepository struct {
	db *platforms.PostgreSQLx
}

func NewLessonRepository(db *platforms.PostgreSQLx) domains.LessonRepository {
	return &lessonRepository{
		db: db,
	}
}

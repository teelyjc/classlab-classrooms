package lessons

import (
	"github.com/teelyjc/classlab/internal/database"
)

type LessonRepository struct {
	db *database.SQL
}

func NewRepository(db *database.SQL) *LessonRepository {
	return &LessonRepository{
		db: db,
	}
}

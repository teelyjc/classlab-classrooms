package lessons

import (
	"database/sql"
	"errors"
	"fmt"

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

func (r *LessonRepository) Create(lesson *Lesson) error {
	query := `INSERT INTO public.lessons (id, classroom_id, title, description, source_key, type, created_at, updated_at)
  VALUES (:id, :classroom_id, :title, :description, :source_key, :type, :created_at, :updated_at)`

	if _, err := r.db.DB.NamedExec(query, lesson); err != nil {
		return fmt.Errorf("unable to execute to create a lesson, %w", err)
	}
	return nil
}

func (r *LessonRepository) Delete(id string, classroomId string) error {
	query := `DELETE FROM public.lessons WHERE id = $1 AND classroom_id = $2`
	if _, err := r.db.DB.Exec(query, id, classroomId); err != nil {
		return fmt.Errorf("unable to execute to delete lesson, %w", err)
	}
	return nil
}

func (r *LessonRepository) Get(classroomId string, lessonId string, lessonType LessonType) (*Lesson, error) {
	query := `SELECT l.* FROM public.lessons l WHERE l.id = $1 AND l.classroom_id = $2 AND l.type = $3`
	var lesson Lesson
	if err := r.db.DB.Get(&lesson, query, lessonId, classroomId, lessonType); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("unable to query and get lesson, %w", err)
	}

	return &lesson, nil
}

func (r *LessonRepository) List(classroomId string, lessonType LessonType) (*[]Lesson, error) {
	query := `SELECT l.* FROM public.lessons l WHERE classroom_id = $1 AND type = $2`
	lessons := []Lesson{}

	if err := r.db.DB.Select(&lessons, query, classroomId, lessonType); err != nil {
		return &lessons, fmt.Errorf("unable to listing all lessons, %w", err)
	}
	return &lessons, nil
}

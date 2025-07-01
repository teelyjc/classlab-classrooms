package repositories

import (
	"fmt"

	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/platforms"
)

type classroomRepository struct {
	db *platforms.PostgreSQLx
}

func NewClassroomRepository(db *platforms.PostgreSQLx) domains.ClassroomRepository {
	return &classroomRepository{
		db: db,
	}
}

func (r *classroomRepository) Create(classroom *domains.Classroom) error {
	query := `INSERT INTO public.classrooms (id, title, description, created_at, updated_at)
  VALUES (:id, :title, :description, :created_at, :updated_at)`

	if _, err := r.db.DB.NamedExec(query, &classroom); err != nil {
		return fmt.Errorf("cannot execute to create classroom, %w", err)
	}
	return nil
}

func (r *classroomRepository) List(limit int, offset int) (*[]domains.Classroom, error) {
	var classrooms = &[]domains.Classroom{}

	if err := r.db.DB.Select(classrooms, "SELECT c.* FROM public.classrooms c LIMIT $1 OFFSET $2", limit, offset); err != nil {
		return nil, fmt.Errorf("cannot list all classrooms, %w", err)
	}
	return classrooms, nil
}

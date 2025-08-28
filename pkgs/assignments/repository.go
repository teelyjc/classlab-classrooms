package assignments

import (
	"fmt"

	"github.com/teelyjc/classlab/internal/database"
)

type AssignmentRepository struct {
	db *database.SQL
}

func NewRepository(db *database.SQL) *AssignmentRepository {
	return &AssignmentRepository{
		db: db,
	}
}

func (r *AssignmentRepository) List(classroomId int, limit int, offset int) (*[]Assignment, error) {
	var assignments []Assignment

	query := `SELECT a.* FROM public.assignments a WHERE a.classroom_id = $1 ORDER BY a.created_at DESC LIMIT $2 OFFSET $3`
	if err := r.db.DB.Select(&assignments, query, classroomId, limit, offset); err != nil {
		return nil, fmt.Errorf("cannot list all assignment, %w", err)
	}

	return &assignments, nil
}

func (r *AssignmentRepository) Create(assignment *Assignment) error {
	query := `INSERT INTO public.assignments (classroom_id, title, description, status, created_at, updated_at, expired_at)
  VALUES (:classroom_id, :title, :description, :status, :created_at, :updated_at, :expired_at)`

	if _, err := r.db.DB.NamedExec(query, assignment); err != nil {
		return fmt.Errorf("cannot execute to create assignment, %w", err)
	}

	return nil
}

func (r *AssignmentRepository) Get(classroomId int, assignmentId int) (*Assignment, error) {
	var assignment Assignment
	query := `SELECT c.* FROM public.assignments c WHERE c.classroom_id = $1 AND c.id = $2`
	if err := r.db.DB.Get(&assignment, query, classroomId, assignmentId); err != nil {
		return nil, fmt.Errorf("cannot get assignment, %w", err)
	}
	return &assignment, nil
}

func (r *AssignmentRepository) Edit(assignment *Assignment) error {
	query := `
  UPDATE public.assignments a
  SET
    title = :title,
    description = :description,
    status = :status,
    expired_at = :expired_at
  WHERE
    a.id = :id AND
    a.classroom_id = :classroom_id`
	if _, err := r.db.DB.NamedExec(query, assignment); err != nil {
		return fmt.Errorf("cannot execute to edit assignment, %w", err)
	}

	return nil
}

func (r *AssignmentRepository) Delete(classroomId int, assignmentId int) error {
	query := `
  DELETE FROM public.assignments a
  WHERE a.id = $1 AND a.classroom_id = $2`
	if _, err := r.db.DB.Exec(query, assignmentId, classroomId); err != nil {
		return fmt.Errorf("cannot execute to delete assignment, %w", err)
	}
	return nil
}

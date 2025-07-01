package repositories

import (
	"fmt"

	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/platforms"
)

type assignmentRepository struct {
	db *platforms.PostgreSQLx
}

func NewAssignmentRepository(db *platforms.PostgreSQLx) domains.AssignmentRepository {
	return &assignmentRepository{
		db: db,
	}
}

func (r *assignmentRepository) List(limit int, offset int) (*[]domains.Assignment, error) {
	var assignments []domains.Assignment
	query := `SELECT a.* FROM public.assignments a LIMIT $1 OFFSET $2`
	if err := r.db.DB.Select(&assignments, query, limit, offset); err != nil {
		return nil, fmt.Errorf("cannot list all assignment, %w", err)
	}

	return &assignments, nil
}

func (r *assignmentRepository) Create(assignment *domains.Assignment) (err error) {
	query := `INSERT INTO public.assignments (id, classroom_id, title, description, status, created_at, updated_at, expired_at)
  VALUES (:id, :classroom_id, :title, :description, :status, :created_at, :updated_at, :expired_at)`

	if _, err = r.db.DB.NamedExec(query, assignment); err != nil {
		err = fmt.Errorf("cannot execute to create assignment, %w", err)
	}

	return
}

func (r *assignmentRepository) Get(id string) (*domains.Assignment, error) {
	var assignment domains.Assignment
	query := `SELECT c.* FROM public.assignments WHERE id = $1`
	if err := r.db.DB.Get(&assignment, query, id); err != nil {
		return nil, fmt.Errorf("cannot get assignment, %w", err)
	}

	return &assignment, nil
}

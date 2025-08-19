package submissions

import (
	"fmt"

	"github.com/teelyjc/classlab/internal/database"
)

type SubmissionRepository struct {
	db *database.SQL
}

func NewRepository(db *database.SQL) *SubmissionRepository {
	return &SubmissionRepository{
		db: db,
	}
}

func (r *SubmissionRepository) Create(submission *Submission) error {
	query := `INSERT INTO public.submissions (id, user_id, classroom_id, assignment_id, paths, created_at, updated_at)
  VALUES (:id, :user_id, :classroom_id, :assignment_id, :paths, :created_at, :updated_at)`

	if _, err := r.db.DB.NamedExec(query, submission); err != nil {
		return fmt.Errorf("cannot execute to create submission, %w", err)
	}
	return nil
}

func (r *SubmissionRepository) Update(submission *Submission) error {
	query := `UPDATE TABLE public.submissions
    SET
      paths = :paths,
      updated_at = NOW()
    WHERE id = :id`
	if _, err := r.db.DB.NamedExec(query, submission); err != nil {
		return fmt.Errorf("cannot execute to update submission, %w", err)
	}
	return nil
}

func (r *SubmissionRepository) Get(id int) (*Submission, error) {
	var submission Submission
	query := `SELECT s.* public.submissions s WHERE id = $1`
	if err := r.db.DB.Get(&submission, query, id); err != nil {
		return nil, fmt.Errorf("cannot query to get submission, %w", err)
	}

	return &submission, nil
}

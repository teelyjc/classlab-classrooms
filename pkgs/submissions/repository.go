package submissions

import (
	"database/sql"
	"errors"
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
	query := `
		INSERT INTO public.submissions (
		  user_id,
		  classroom_id,
		  assignment_id,
			path,
		  created_at)
		VALUES (
		  :user_id,
		  :classroom_id,
		  :assignment_id,
			:path,
		  :created_at)`
	if _, err := r.db.DB.NamedExec(query, submission); err != nil {
		return fmt.Errorf("cannot execute to update or insert submission, %w", err)
	}
	return nil
}

func (r *SubmissionRepository) Get(submissionId int, assignmentId int, classroomId int) (*Submission, error) {
	var submission Submission
	query := `SELECT s.* FROM public.submissions s
    WHERE
      s.id = $1 AND
      s.classroom_id = $2 AND
      s.assignment_id = $3`
	if err := r.db.DB.Get(&submission, query, submissionId, classroomId, assignmentId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("cannot query to get submission, %w", err)
	}

	return &submission, nil
}

func (r *SubmissionRepository) List(classroomId int, assignmentId int) (*[]SubmissionInfo, error) {
	submissions := []SubmissionInfo{}
	query := `
	SELECT
    s.id AS submission_id,
    s.assignment_id,
    s.classroom_id,
    s.created_at,
    CONCAT(u.firstname, ' ', u.lastname) AS owner_fullname
  FROM public.submissions s
  INNER JOIN public.users u ON s.user_id = u.id
  WHERE s.classroom_id = $1 AND
        s.assignment_id = $2`
	if err := r.db.DB.Select(&submissions, query, classroomId, assignmentId); err != nil {
		return &submissions, fmt.Errorf("cannot query to get submissions, %w", err)
	}

	return &submissions, nil
}

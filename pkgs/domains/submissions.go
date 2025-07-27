package domains

import "time"

type Submission struct {
	Id           string    `json:"id" db:"id"`
	UserId       string    `json:"userId" db:"user_id"`
	AssignmentId string    `json:"assignmentId" db:"assignment_id"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time `json:"updatedAt" db:"updated_at"`
}

type (
	SubmissionRepository interface {
	}
	SubmissionUsecases interface {
	}
)

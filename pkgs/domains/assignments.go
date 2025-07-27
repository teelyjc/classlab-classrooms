package domains

import (
	"time"
)

type AssignmentStatus string

const (
	AssignmentStatusDraft   AssignmentStatus = "Draft"
	AssignmentStatusCreated AssignmentStatus = "Created"
)

// * NOTE: an assignment should be created within a classroom, and cannot be submitted if expired
type Assignment struct {
	Id          int              `json:"id"                  db:"id"`
	ClassroomId int              `json:"classroomId"         db:"classroom_id"`
	Title       string           `json:"title"               db:"title"`
	Description string           `json:"description"         db:"description"`
	Status      AssignmentStatus `json:"status"              db:"status"`
	CreatedAt   time.Time        `json:"createdAt"           db:"created_at"`
	UpdatedAt   time.Time        `json:"updatedAt"           db:"updated_at"`
	ExpiredAt   *time.Time       `json:"expiredAt,omitempty" db:"expired_at"`
}

type CreateAssignment struct {
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Status      AssignmentStatus `json:"status"`
	ExpiredAt   *time.Time       `json:"expiredAt,omitempty"`
}

type UpdateAssignment struct {
	Title       string           `json:"title"`
	Description string           `json:"description" `
	Status      AssignmentStatus `json:"status"`
	ExpiredAt   *time.Time       `json:"expiredAt,omitempty"`
}

type (
	AssignmentRepository interface {
		List(limit int, offset int) (*[]Assignment, error)
		Get(classroomId int, assignmentId int) (*Assignment, error)
		Create(*Assignment) error
		Edit(*Assignment) error
		Delete(classroomId int, assignmentId int) error
	}
	AssignmentUsecases interface {
		List(*ListOptions) (*[]Assignment, error)
		Get(classroomId int, assignmentId int) (*Assignment, error)
		Create(classroomId int, assignment *CreateAssignment) error
		Edit(classroomId int, assignmentId int, assignment *UpdateAssignment) error
		Delete(classroomId int, assignmentId int) error
	}
)

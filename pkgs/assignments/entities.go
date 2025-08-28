package assignments

import "time"

type AssignmentStatus string

const (
	AssignmentStatusCreated AssignmentStatus = "Created"
	AssignmentStatusExpired AssignmentStatus = "Expired"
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

type ListOptions struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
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

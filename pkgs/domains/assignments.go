package domains

import "time"

type AssignmentStatus string

const (
	AssignmentStatusDraft   AssignmentStatus = "Draft"
	AssignmentStatusCreated AssignmentStatus = "Created"
)

// * NOTE: an assignment should be created within a classroom, and cannot be submitted if expired
type Assignment struct {
	Id          string           `json:"id"                  db:"id"`
	ClassroomId string           `json:"classroomId"         db:"classroom_id"`
	Title       string           `json:"title"               db:"title"`
	Description string           `json:"description"         db:"description"`
	Status      AssignmentStatus `json:"status"              db:"status"`
	CreatedAt   time.Time        `json:"createdAt"           db:"created_at"`
	UpdatedAt   time.Time        `json:"updatedAt"           db:"updated_at"`
	ExpiredAt   *time.Time       `json:"expiredAt,omitempty" db:"expired_at"`
}

type AssignmentRepository interface {
	Create(*Assignment) error
	List(limit int, offset int) (*[]Assignment, error)
	Get(id string) (*Assignment, error)
}

type AssignmentUsecases interface{}

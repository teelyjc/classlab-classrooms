package domains

import "time"

type Classroom struct {
	Id          string    `json:"id"          db:"id"`
	Title       string    `json:"title"       db:"title"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"createdAt"   db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt"   db:"updated_at"`
}

type ClassroomRepository interface {
	Create(*Classroom) error
	List(limit int, offset int) (*[]Classroom, error)
}

type ClassroomUsecases interface {
	Create(*ClassroomCreateOptions) error
	List(*ListOptions) (*[]Classroom, error)
}

type ClassroomCreateOptions struct {
	Title       string `json:"title"       validate:"required"`
	Description string `json:"description" validate:"required"`
}

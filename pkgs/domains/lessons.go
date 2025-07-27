package domains

import "time"

type Lesson struct {
	Id          string    `json:"id" db:"id"`
	ClassroomId string    `json:"classroomId" db:"classroom_id"`
	SourceUrl   string    `json:"sourceUrl" db:"source_url"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

type (
	LessonRepository interface {
	}
	LessonUsecases interface {
	}
)

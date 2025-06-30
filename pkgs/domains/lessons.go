package domains

import "time"

type Lesson struct {
	Id           string    `json:"id" db:"id"`
	AssignmentId string    `json:"assignmentId" db:"assignment_id"`
	SourceUrl    string    `json:"sourceUrl" db:"source_url"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time `json:"updatedAt" db:"updated_at"`
}

type LessonRepository interface{}

type LessonUsecases interface{}

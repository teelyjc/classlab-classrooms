package lessons

import (
	"io"
	"time"
)

type LessonType string

const (
	TypeVideo    LessonType = "video"
	TypeDocument LessonType = "document"
)

type Lesson struct {
	Id          string     `json:"id" db:"id"`
	ClassroomId string     `json:"classroomId" db:"classroom_id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description" db:"description"`
	SourceKey   string     `json:"sourceKey" db:"source_key"`
	Type        LessonType `json:"type" db:"type"`
	CreatedAt   time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time  `json:"updatedAt" db:"updated_at"`
}

type Metadata struct {
	Buffer        io.ReadCloser
	ContentType   string
	ContentRange  string
	ContentLength int64
}

type LessonMetadata struct {
	ClassroomId string
	Filename    string
	Title       string `json:"title"`
	Description string `json:"description"`
}

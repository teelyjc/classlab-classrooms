package submissions

import "time"

type Submission struct {
	Id           int       `json:"id" db:"id"`
	UserId       string    `json:"userId" db:"user_id"`
	ClassroomId  int       `json:"classroomId" db:"classroom_id"`
	AssignmentId int       `json:"assignmentId" db:"assignment_id"`
	Paths        []string  `json:"paths" db:"paths"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time `json:"updatedAt" db:"updated_at"`
}

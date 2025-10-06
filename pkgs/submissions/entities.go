package submissions

import (
	"time"
)

type Submission struct {
	Id           int       `json:"id" db:"id"`
	UserId       string    `json:"userId" db:"user_id"`
	ClassroomId  int       `json:"classroomId" db:"classroom_id"`
	AssignmentId int       `json:"assignmentId" db:"assignment_id"`
	Path         string    `json:"path" db:"path"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
}

type SubmissionInfo struct {
	SubmissionId string    `json:"submissionId" db:"submission_id"`
	Fullname     string    `json:"ownerFullname" db:"owner_fullname"`
	ClassroomId  string    `json:"classroomId" db:"classroom_id"`
	AssignmentId string    `json:"assignmentId" db:"assignment_id"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
}

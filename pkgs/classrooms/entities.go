package classrooms

import (
	"time"
)

type ClassroomParticipantRoles string

const (
	ClassroomOwner   ClassroomParticipantRoles = "Owner"
	ClassroomCoOwner ClassroomParticipantRoles = "Co-Owner"
	ClassroomMember  ClassroomParticipantRoles = "Member"
)

type Classroom struct {
	Id          int       `json:"id"          db:"id"`
	Title       string    `json:"title"       db:"title"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"createdAt"   db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt"   db:"updated_at"`
}

type Invitation struct {
	Id          int       `json:"id" db:"id"`
	ClassroomId int       `json:"classroomId" db:"classroom_id"`
	Code        string    `json:"code" db:"code"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	ExpiredAt   time.Time `json:"expiredAt" db:"expired_at"`
}

type ListOptions struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

type ShortInfoClassroom struct {
	Classroom
	ParticipantCount int    `json:"participantCount" db:"participant_count"`
	AssignmentCount  int    `json:"assignmentCount" db:"assignment_count"`
	OwnerName        string `json:"ownerName" db:"owner_name"`
}

type ClassroomParticipant struct {
	Id          int                       `json:"id" db:"id"`
	UserId      string                    `json:"userId" db:"user_id"`
	ClassroomId int                       `json:"classroomId" db:"classroom_id"`
	JoinedAt    time.Time                 `json:"joinedAt" db:"joined_at"`
	Role        ClassroomParticipantRoles `json:"role" db:"role"`
}

type CreateClassroom struct {
	Title       string `json:"title"       validate:"required"`
	Description string `json:"description" validate:"required"`
}

type JoinByInvitationCode struct {
	Code string `json:"code"`
}

type Participant struct {
	Id        string    `json:"id" db:"id"`
	Firstname string    `json:"firstname" db:"firstname"`
	Lastname  string    `json:"lastname" db:"lastname"`
	JoinedAt  time.Time `json:"joinedAt" db:"joined_at"`
	Role      string    `json:"role" db:"role"`
}

type ClassroomUpdate struct {
	Id          int    `json:"id" db:"id"`
	Title       string `json:"title" db:"title"`
	Description string `json:"description" db:"description"`
}

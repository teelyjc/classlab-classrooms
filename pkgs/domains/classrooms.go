package domains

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

type (
	ClassroomRepository interface {
		Create(userId string, classroom *Classroom) error
		CreateInvitation(invitation *Invitation) error
		DeleteInvitation(invitationId int) error
		Get(id int) (*ShortInfoClassroom, error)
		List(userId string, options *ListOptions) (*[]ShortInfoClassroom, error)
		AddParticipant(userId string, classroomId int) error
	}
	ClassroomUsecases interface {
		Create(userId string, classroom *CreateClassroom) error
		CreateInvitation(classroomId int, expiresTime time.Time) error
		List(userId string, options *ListOptions) (*[]ShortInfoClassroom, error)
		Get(id int) (*ShortInfoClassroom, error)
		JoinClassroom(userId string, classroomId int) error
	}
)

type CreateClassroom struct {
	Title       string `json:"title"       validate:"required"`
	Description string `json:"description" validate:"required"`
}

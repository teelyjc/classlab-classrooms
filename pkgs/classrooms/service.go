package classrooms

import (
	"time"

	"github.com/teelyjc/classlab/internal/generators"
	"github.com/teelyjc/classlab/pkgs/domains/errs"
	"github.com/teelyjc/classlab/pkgs/users"
)

type ClassroomService struct {
	userRepository      *users.UserRepository
	classroomRepository *ClassroomRepository
}

func NewService(
	userRepository *users.UserRepository,
	classroomRepository *ClassroomRepository,
) *ClassroomService {
	return &ClassroomService{
		userRepository:      userRepository,
		classroomRepository: classroomRepository,
	}
}

func (u *ClassroomService) Create(userId string, classroom *CreateClassroom) error {
	user, err := u.userRepository.Get(userId)
	if err != nil {
		return errs.New(errs.ErrNotFound, "cannot get user", err)
	}

	if user.Role != users.ProUser {
		return errs.New(errs.ErrBadRequest, "only pro user can create classroom")
	}

	id := generators.GetIntId()

	if err := u.classroomRepository.Create(
		user.Id,
		&Classroom{
			Id:          id,
			Title:       classroom.Title,
			Description: classroom.Description,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	); err != nil {
		return errs.New(errs.ErrCreateClassroom, "cannot create classroom", err)
	}

	expiresTime := time.Now().Add(24 * time.Hour)
	if err := u.CreateInvitation(id, expiresTime); err != nil {
		return errs.New(errs.ErrBadRequest, "cannot create invitation for classroom", err)
	}
	return nil
}

func (u *ClassroomService) CreateInvitation(classroomId int, expiresTime time.Time) error {
	classroom, err := u.classroomRepository.Get(classroomId)
	if err != nil {
		return errs.New(errs.ErrNotFound, "cannot create invitation", err)
	}

	if err := u.classroomRepository.CreateInvitation(
		&Invitation{
			ClassroomId: classroom.Id,
			Code:        generators.GetString(8),
			CreatedAt:   time.Now(),
			ExpiredAt:   expiresTime,
		},
	); err != nil {
		return errs.New(errs.ErrBadRequest, "cannot create invitation", err)
	}

	return nil
}

func (u *ClassroomService) GetInvitationByClassroomId(classroomId int) (*Invitation, error) {
	invitation, err := u.classroomRepository.GetInvitationByClassroonId(classroomId)
	if err != nil {
		return nil, err
	}
	return invitation, nil
}

func (u *ClassroomService) RemoveParticipant(classroomId int, userId string) error {
	if err := u.classroomRepository.RemoveParticipantByUserId(userId, classroomId); err != nil {
		return err
	}
	return nil
}

func (u *ClassroomService) UpsertInvitationByClassroomId(classroomId int) error {
	code := generators.GetString(8)
	expiresTime := time.Now().Add(24 * time.Hour)
	if err := u.classroomRepository.UpsertInvitationCode(classroomId, expiresTime, code); err != nil {
		return err
	}
	return nil
}

func (u *ClassroomService) List(userId string, options *ListOptions) (*[]ShortInfoClassroom, error) {
	classrooms, err := u.classroomRepository.List(userId, options)
	if err != nil {
		return &[]ShortInfoClassroom{}, errs.New(errs.ErrListClassroom, "cannot list all classroom", err)
	}

	return classrooms, nil
}

func (u *ClassroomService) Get(id int) (*ShortInfoClassroom, error) {
	classroom, err := u.classroomRepository.Get(id)
	if err != nil {
		return nil, errs.New(errs.ErrNotFound, "cannot get classroom", err)
	}

	return classroom, nil
}

func (u *ClassroomService) JoinClassroom(userId string, classroomId int) error {
	user, err := u.userRepository.Get(userId)
	if err != nil {
		return errs.New(errs.ErrBadRequest, "unable to get user", err)
	}

	classroom, err := u.classroomRepository.Get(classroomId)
	if err != nil {
		return errs.New(errs.ErrBadRequest, "unable to get classroom", err)
	}

	if err := u.classroomRepository.AddParticipant(user.Id, classroom.Id); err != nil {
		return errs.New(errs.ErrBadRequest, "unable to add participant", err)
	}
	return nil
}

func (u *ClassroomService) JoinByInvitationCode(userId string, code string) error {
	if err := u.classroomRepository.JoinByInvitationCode(userId, code); err != nil {
		return err
	}

	return nil
}

func (u *ClassroomService) ListParticipants(classroomId string) (*[]Participant, error) {
	user, err := u.classroomRepository.ListParticipants(classroomId)
	if err != nil {
		return user, err
	}
	return user, nil
}

func (u *ClassroomService) UpdateClassroom(classroom *ClassroomUpdate) error {
	if err := u.classroomRepository.UpdateClassroom(
		&Classroom{
			Id:          classroom.Id,
			Title:       classroom.Title,
			Description: classroom.Description,
		}); err != nil {
		return err
	}
	return nil
}

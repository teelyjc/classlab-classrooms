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

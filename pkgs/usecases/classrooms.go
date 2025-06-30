package usecases

import (
	"strconv"
	"time"

	"github.com/teelyjc/classlab-students-platform/internal/generators"
	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/pkgs/domains/errs"
)

type classroomUsecases struct {
	classroomRepository domains.ClassroomRepository
}

func NewClassroomUsecases(classroomRepository domains.ClassroomRepository) domains.ClassroomUsecases {
	return &classroomUsecases{
		classroomRepository: classroomRepository,
	}
}

func (u *classroomUsecases) Create(options *domains.ClassroomCreateOptions) (err error) {
	if err = u.classroomRepository.Create(
		&domains.Classroom{
			Id:          strconv.Itoa(generators.GetIntId()),
			Title:       options.Title,
			Description: options.Description,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}); err != nil {
		err = errs.New(errs.ErrCreateClassroom, "cannot create classroom", err)
	}

	return
}

func (u *classroomUsecases) List(options *domains.ListOptions) (classrooms *[]domains.Classroom, err error) {
	classrooms, err = u.classroomRepository.List(options.Limit, options.Offset)
	if err != nil {
		err = errs.New(errs.ErrListClassroom, "cannot list all classroom", err)
	}

	return
}

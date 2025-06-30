package usecases

import (
	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/pkgs/domains/errs"
)

type assignmentUsecases struct {
	assignmentRepository domains.AssignmentRepository
}

func NewAssignmentUsecases(assignmentRepository domains.AssignmentRepository) domains.AssignmentUsecases {
	return &assignmentUsecases{
		assignmentRepository: assignmentRepository,
	}
}

func (u *assignmentUsecases) List(options domains.ListOptions) (assignments *[]domains.Assignment, err error) {
	assignments, err = u.assignmentRepository.List(options.Limit, options.Offset)
	if err != nil {
		err = errs.New(errs.ErrListAssignment, "cannot list all assignments", err)
	}
	return
}

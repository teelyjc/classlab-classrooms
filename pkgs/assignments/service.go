package assignments

import (
	"time"

	"github.com/teelyjc/classlab/internal/storage"
	"github.com/teelyjc/classlab/pkgs/domains/errs"
)

type AssignmentService struct {
	storage              *storage.S3Storage
	assignmentRepository *AssignmentRepository
}

func NewService(
	storage *storage.S3Storage,
	assignmentRepository *AssignmentRepository,
) *AssignmentService {
	return &AssignmentService{
		storage:              storage,
		assignmentRepository: assignmentRepository,
	}
}

func (u *AssignmentService) List(classroomId int, options *ListOptions) (*[]Assignment, error) {
	assignments, err := u.assignmentRepository.List(classroomId, options.Limit, options.Offset)
	if err != nil {
		return nil, errs.New(errs.ErrListAssignment, "cannot list all assignments", err)
	}

	return assignments, nil
}

func (u *AssignmentService) Get(classroomId int, assignmentId int) (*Assignment, error) {
	assignment, err := u.assignmentRepository.Get(classroomId, assignmentId)
	if err != nil {
		return nil, errs.New(errs.ErrListAssignment, "cannot get assignment", err)
	}

	return assignment, nil
}

func (u *AssignmentService) Create(classroomId int, assignment *CreateAssignment) error {
	currentTime := time.Now()
	if err := u.assignmentRepository.Create(
		&Assignment{
			Title:       assignment.Title,
			ClassroomId: classroomId,
			Description: assignment.Description,
			Status:      assignment.Status,
			CreatedAt:   currentTime,
			UpdatedAt:   currentTime,
			ExpiredAt:   assignment.ExpiredAt,
		}); err != nil {
		return errs.New(errs.ErrBadRequest, "cannot create assignment", err)
	}

	return nil
}

func (u *AssignmentService) Edit(classroomId int, assignmentId int, assignment *UpdateAssignment) error {
	if err := u.assignmentRepository.Edit(
		&Assignment{
			Id:          assignmentId,
			ClassroomId: classroomId,
			Title:       assignment.Title,
			Description: assignment.Description,
			Status:      assignment.Status,
			UpdatedAt:   time.Now(),
			ExpiredAt:   assignment.ExpiredAt,
		}); err != nil {
		return errs.New(errs.ErrBadRequest, "cannot edit assignment", err)
	}
	return nil
}

func (u *AssignmentService) Delete(classroomId int, assignmentId int) error {
	if err := u.assignmentRepository.Delete(classroomId, assignmentId); err != nil {
		return errs.New(errs.ErrBadRequest, "cannot delete assignment", err)
	}
	return nil
}

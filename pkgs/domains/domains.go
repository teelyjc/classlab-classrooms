package domains

import "github.com/teelyjc/classlab-students-platform/platforms"

type (
	Repositories struct {
		UserRepository       UserRepository
		SessionRepository    SessionRepository
		ClassroomRepository  ClassroomRepository
		AssignmentRepository AssignmentRepository
		LessonRepository     LessonRepository
		SubmissionRepository SubmissionRepository
	}
	Usecases struct {
		AssignmentUsecases AssignmentUsecases
		AuthUsecases       AuthUsecases
		ClassroomUsecases  ClassroomUsecases
		LessonUsecases     LessonUsecases
		SessionUsecases    SessionUsecases
		SubmissionUsecases SubmissionUsecases
		UserUsecases       UserUsecases
	}
)

type Platforms struct {
	PostgreSQLx platforms.PostgreSQLx
	MinIO       platforms.Storage
}

type ListOptions struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

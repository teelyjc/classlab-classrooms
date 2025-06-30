package domains

import "github.com/teelyjc/classlab-students-platform/platforms"

type Repositories struct {
	UserRepository       UserRepository
	SessionRepository    SessionRepository
	ClassroomRepository  ClassroomRepository
	AssignmentRepository AssignmentRepository
}

type Usecases struct {
	AuthUsecases       AuthUsecases
	UserUsecases       UserUsecases
	SessionUsecases    SessionUsecases
	ClassroomUsecases  ClassroomUsecases
	AssignmentUsecases AssignmentUsecases
}

type Platforms struct {
	PostgreSQLx platforms.PostgreSQLx
	MinIO       platforms.Storage
}

type ListOptions struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

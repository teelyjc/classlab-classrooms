package pkgs

import (
	"go.uber.org/zap"

	"github.com/teelyjc/classlab/internal/config"
	"github.com/teelyjc/classlab/internal/database"
	"github.com/teelyjc/classlab/internal/storage"

	"github.com/teelyjc/classlab/pkgs/assignments"
	"github.com/teelyjc/classlab/pkgs/auth"
	"github.com/teelyjc/classlab/pkgs/classrooms"
	"github.com/teelyjc/classlab/pkgs/lessons"
	"github.com/teelyjc/classlab/pkgs/sessions"
	"github.com/teelyjc/classlab/pkgs/submissions"
	"github.com/teelyjc/classlab/pkgs/users"
)

type Repositories struct {
	AssignmentRepository *assignments.AssignmentRepository
	ClassroomRepository  *classrooms.ClassroomRepository
	LessonRepository     *lessons.LessonRepository
	SessionRepository    *sessions.SessionRepository
	SubmissionRepository *submissions.SubmissionRepository
	UserRepository       *users.UserRepository
}

type Services struct {
	AuthService       *auth.AuthService
	AssignmentService *assignments.AssignmentService
	ClassroomService  *classrooms.ClassroomService
	LessonService     *lessons.LessonService
	SessionService    *sessions.SessionService
	SubmissionService *submissions.SubmissionService
	UserService       *users.UserService
}

type Platforms struct {
	cfg *config.ConfigSpecs
	db  *database.SQL
	s3  *storage.S3Storage
}

func InitRepositories(platforms *Platforms) *Repositories {
	return &Repositories{
		AssignmentRepository: assignments.NewRepository(platforms.db),
		ClassroomRepository:  classrooms.NewRepository(platforms.db),
		LessonRepository:     lessons.NewRepository(platforms.db),
		SessionRepository:    sessions.NewRepository(platforms.db),
		SubmissionRepository: submissions.NewRepository(platforms.db),
		UserRepository:       users.NewRepository(platforms.db),
	}
}

func InitServices(
	platforms *Platforms,
	repositories *Repositories,
) *Services {
	assignmentService := assignments.NewService(platforms.s3, repositories.AssignmentRepository)
	classroomService := classrooms.NewService(repositories.UserRepository, repositories.ClassroomRepository)
	lessonService := lessons.NewService(platforms.s3, repositories.LessonRepository)
	sessionService := sessions.NewService(&platforms.cfg.Session, repositories.SessionRepository)
	userService := users.NewService(platforms.s3, repositories.UserRepository)
	submissionService := submissions.NewService(platforms.s3, repositories.SubmissionRepository)
	authService := auth.NewService(userService, sessionService)

	return &Services{
		AssignmentService: assignmentService,
		ClassroomService:  classroomService,
		LessonService:     lessonService,
		AuthService:       authService,
		SessionService:    sessionService,
		UserService:       userService,
		SubmissionService: submissionService,
	}
}

func InitPlatforms(configPath string) *Platforms {
	cfg, err := config.Load(configPath)
	if err != nil {
		zap.S().Fatal("unable to load config from file", zap.Error(err))
	} else {
		zap.S().Info("Successfully loaded a configuration")
	}

	db, err := database.New(&cfg.Postgresql)
	if err != nil {
		zap.S().Fatal("unable to establish database connection", zap.Error(err))
	} else {
		zap.S().Info("Successfully established the database connection")
	}

	s3, err := storage.NewS3(&cfg.Storage)
	if err != nil {
		zap.S().Fatal("unable to connect to S3 storage", zap.Error(err))
	} else {
		zap.S().Info("Successfully connected to S3 storage")
	}

	return &Platforms{
		cfg: cfg,
		db:  db,
		s3:  s3,
	}
}

func (p *Platforms) GetConfig() *config.ConfigSpecs {
	return p.cfg
}

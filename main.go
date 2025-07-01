package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/teelyjc/classlab-students-platform/internal/config"
	"github.com/teelyjc/classlab-students-platform/internal/constants"
	_ "github.com/teelyjc/classlab-students-platform/internal/logger"
	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/pkgs/repositories"
	"github.com/teelyjc/classlab-students-platform/pkgs/usecases"
	"github.com/teelyjc/classlab-students-platform/platforms"
	"go.uber.org/zap"

	"github.com/teelyjc/classlab-students-platform/server"
)

var (
	cfg     *config.ConfigSpecs
	db      *platforms.PostgreSQLx
	storage *platforms.Storage
	err     error
)

func init() {
	if constants.IsDevelopment {
		zap.S().Warnln("Running in Development Mode.")
	}

	var configPath string
	flag.StringVar(&configPath, "config", "./configs/config.yaml", "path to a config file")
	flag.Parse()

	cfg, err = config.Load(configPath)
	if err != nil {
		zap.S().Fatal("❌ Cannot load config from file", zap.Error(err))
	}
	zap.S().Info("✅ Successfully loaded configuration")

	db, err = platforms.NewPostgreSQLx(&cfg.Postgresql)
	if err != nil {
		zap.S().Fatal("❌ Cannot connect to PostgreSQL", zap.Error(err))
	}
	zap.S().Info("✅ Successfully connected to PostgreSQL")

	storage, err = platforms.NewStorage(&cfg.Storage)
	if err != nil {
		zap.S().Fatal("❌ Cannot connect to MinIO", zap.Error(err))
	}
	zap.S().Info("✅ Successfully connected to MinIO")
}

// @title ClassLab Classroom Platform
// @version 1.0.0
// @description An Open-Source Classroom Platform
// @contact.name Tannatee Juchan
// @contact.email teelyjc@gmail.com
func main() {
	repositories := &domains.Repositories{
		AssignmentRepository: repositories.NewAssignmentRepository(db),
		ClassroomRepository:  repositories.NewClassroomRepository(db),
		InvitationRepository: repositories.NewInvitationRepository(db),
		LessonRepository:     repositories.NewLessonRepository(db),
		SessionRepository:    repositories.NewSessionRepository(db),
		SubmissionRepository: repositories.NewSubmissionRepository(db),
		UserRepository:       repositories.NewUserRepository(db),
	}

	usecases := initUsecases(cfg, repositories)

	server := server.New(cfg, usecases)
	go func() {
		if err := server.Start(); err != nil {
			zap.S().Fatal("❌ Cannot start server", zap.Error(err))
		}
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	<-signals

	server.Shutdown()
}

func initUsecases(cfg *config.ConfigSpecs, repositories *domains.Repositories) *domains.Usecases {
	assignmentUsecases := usecases.NewAssignmentUsecases(repositories.AssignmentRepository)
	classroomsUsecases := usecases.NewClassroomUsecases(repositories.ClassroomRepository)
	lessonUsecases := usecases.NewLessonUsecases(repositories.LessonRepository)
	sessionUsecases := usecases.NewSessionUsecases(&cfg.Session, repositories.SessionRepository)
	submissionUsecases := usecases.NewSubmissionUsecases(repositories.SubmissionRepository)
	userUsecases := usecases.NewUserUsecases(repositories.UserRepository)
	authUsecases := usecases.NewAuthUsecases(userUsecases, sessionUsecases)
	invitationUsecases := usecases.NewInvitationUsecases(repositories.InvitationRepository)

	return &domains.Usecases{
		AuthUsecases:       authUsecases,
		AssignmentUsecases: assignmentUsecases,
		ClassroomUsecases:  classroomsUsecases,
		UserUsecases:       userUsecases,
		InvitationUsecases: invitationUsecases,
		SessionUsecases:    sessionUsecases,
		SubmissionUsecases: submissionUsecases,
		LessonUsecases:     lessonUsecases,
	}
}

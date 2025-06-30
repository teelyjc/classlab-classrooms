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
// @description This is an api specs for ClassLab Students Platform.
// @contact.name Tannatee Juchan
// @contact.email teelyjc@gmail.com
func main() {
	repositories := &domains.Repositories{
		ClassroomRepository: repositories.NewClassroomRepository(db),
		UserRepository:      repositories.NewUserRepository(db),
	}

	usecases := &domains.Usecases{
		ClassroomUsecases: usecases.NewClassroomUsecases(repositories.ClassroomRepository),
		UserUsecases:      usecases.NewUserUsecases(repositories.UserRepository),
	}

	server := server.New(cfg, repositories, usecases)
	go server.Start()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	<-signals

	server.Shutdown()
}

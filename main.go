package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/teelyjc/classlab/internal/constants"
	"github.com/teelyjc/classlab/internal/logger"
	"github.com/teelyjc/classlab/internal/server"

	"github.com/teelyjc/classlab/pkgs"

	"go.uber.org/zap"
)

// @title ClassLab Classroom Platform
// @version 1.0.0
// @description An Open-Source Classroom Platform
// @contact.name Tannatee Juchan
// @contact.email teelyjc@gmail.com
func main() {
	logger.SetupLogger()
	defer zap.S().Sync()

	if constants.IsDevelopment {
		zap.S().Warnln("Running in Development Mode.")
	}

	var configPath string
	flag.StringVar(&configPath, "config", "./configs/config.yaml", "path to a config file")
	flag.Parse()

	platforms := pkgs.InitPlatforms(configPath)
	repositories := pkgs.InitRepositories(platforms)
	services := pkgs.InitServices(platforms, repositories)

	server := server.New(platforms.GetConfig(), services)
	go server.Run()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	<-signals

	server.Shutdown()
}

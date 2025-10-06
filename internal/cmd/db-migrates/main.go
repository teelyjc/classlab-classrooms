package main

import (
	"flag"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/teelyjc/classlab/internal/config"
	"github.com/teelyjc/classlab/internal/logger"
	"go.uber.org/zap"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	logger.SetupLogger()
	defer zap.S().Sync()

	var configPath string
	flag.StringVar(&configPath, "config", "./configs/config.yaml", "path to a config file")
	flag.Parse()

	cfg, err := config.Load(configPath)
	if err != nil {
		zap.S().Fatal("❌ Cannot load config from file", zap.Error(err))
	}
	zap.S().Info("✅ Successfully loaded configuration")

	m, err := migrate.New(
		"file://./others/db-migrations",
		fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable",
			cfg.Postgresql.User,
			cfg.Postgresql.Password,
			cfg.Postgresql.Host,
			cfg.Postgresql.Port,
			cfg.Postgresql.Database,
		),
	)
	if err != nil {
		zap.S().Fatal("can't init migrate instance", zap.Error(err))
	}

	if err := m.Up(); err != nil {
		zap.S().Fatal("can't migrate theses migrations", zap.Error(err))
	}

	zap.S().Info("✅ Successfully loaded migrations")
}

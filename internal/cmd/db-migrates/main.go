package main

import (
	"flag"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/teelyjc/classlab-students-platform/internal/config"
	"go.uber.org/zap"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	_ "github.com/teelyjc/classlab-students-platform/internal/logger"
)

var (
	cfg *config.ConfigSpecs
	m   *migrate.Migrate
	err error
)

func init() {
	var configPath string
	flag.StringVar(&configPath, "config", "./configs/config.json", "path to a config file")
	flag.Parse()

	cfg, err = config.Load(configPath)
	if err != nil {
		zap.S().Fatal("❌ Cannot load config from file", zap.Error(err))
	}
	zap.S().Info("✅ Successfully loaded configuration")
}

func main() {
	m, err = migrate.New(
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

package hooks

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func OnListen(ld fiber.ListenData) error {
	zap.S().Infof("🚀 Ready, Listening on %s", ld.Port)
	return nil
}

func OnShutdown() error {
	zap.S().Info("👋🏻 Shutdown successfully")
	return nil
}

package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/teelyjc/classlab-students-platform/internal/config"
)

func Cors(cfg *config.ServerConfig) fiber.Handler {
	return cors.New(cors.Config{
		AllowCredentials: true,
		AllowOrigins:     strings.Join(cfg.Cors, ","),
	})
}

package middlewares

import (
	"time"

	"github.com/docker/go-units"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func Logger() fiber.Handler {
	// ignorePaths := []string{}

	return func(ctx *fiber.Ctx) error {
		s := time.Now()
		method := ctx.Method()
		path := ctx.Path()

		defer func() {
			e := time.Since(s)
			status := ctx.Response().StatusCode()
			size := len(ctx.Response().Body())

			zap.S().Infof("%d - %s %s %s %s", status, method, e.String(), path, units.BytesSize(float64(size)))
		}()

		chainErr := ctx.Next()
		if chainErr != nil {
			if err := ctx.App().ErrorHandler(ctx, chainErr); err != nil {
				return nil
			}
		}

		return nil
	}
}

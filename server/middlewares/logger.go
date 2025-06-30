package middlewares

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func Logger() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		s := time.Now()
		method := ctx.Method()
		path := ctx.Path()

		defer func() {
			e := time.Since(s)
			status := ctx.Response().StatusCode()
			id := GetRequestIdentifierFromCtx(ctx)

			zap.S().
				Infof("%d - %s %s %s %s", status, method, e.String(), path, id)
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

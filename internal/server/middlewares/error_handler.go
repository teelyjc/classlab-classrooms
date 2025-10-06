package middlewares

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/internal/server/response"
	"github.com/teelyjc/classlab/pkgs/domains/errs"
	"go.uber.org/zap"
)

func ErrorHandler() fiber.ErrorHandler {
	return func(ctx *fiber.Ctx, err error) error {
		code := 500

		var e *errs.Err
		if errors.As(err, &e) {
			status, ok := errs.ErrorStatusCodeToHttpStatus[e.StatusCode]
			if ok {
				code = status
			}

			zap.S().Error(err)
			return response.Error(ctx, status, e)
		}

		zap.S().Error(err)
		return ctx.Status(code).SendString("Huge apologies for this fine inconvenience…")
	}
}

func NotFoundHandler() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		return nil
	}
}

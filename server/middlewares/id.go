package middlewares

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const requestCtxKey string = "requestIdentifier"

func RequestIdentifier() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		rid := ctx.Get(requestCtxKey, uuid.NewString())
		ctx.Locals(requestCtxKey, rid)

		return ctx.Next()
	}
}

func GetRequestIdentifierFromCtx(c *fiber.Ctx) string {
	rid, ok := c.Locals(requestCtxKey).(string)
	if !ok {
		return ""
	}

	return rid
}

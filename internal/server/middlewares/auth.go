package middlewares

import (
	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/internal/server/response"
	"github.com/teelyjc/classlab/pkgs/auth"
	"github.com/teelyjc/classlab/pkgs/users"
)

const UserLocalsCtxKey = "usersCtx"

func NewAuthMiddleware(authService *auth.AuthService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		sid := ctx.Cookies("sid")

		user, err := authService.Me(sid)
		if err != nil {
			return response.Error(ctx, 401, err)
		}

		ctx.Locals(UserLocalsCtxKey, user)
		return ctx.Next()
	}
}

func GetUserFromCtx(ctx *fiber.Ctx) *users.User {
	return ctx.Locals(UserLocalsCtxKey).(*users.User)
}

package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/internal/server/middlewares"
	"github.com/teelyjc/classlab/internal/server/response"
	"github.com/teelyjc/classlab/pkgs/auth"
	"go.uber.org/zap"
)

type AuthController struct {
	authService *auth.AuthService
}

func NewAuthController(authService *auth.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// @Summary Returns the current authenticated user's info.
// @Tags auth
// @Accept json
// @Produce json
// @Router /auth/me [get]
func (c *AuthController) Me(ctx *fiber.Ctx) error {
	user := middlewares.GetUserFromCtx(ctx)
	return response.New(ctx, 200, user)
}

// @Summary Handles user signin and begins the session.
// @Tags auth
// @Accept json
// @Produce json
// @Router /auth/signin [post]
func (c *AuthController) SignIn(ctx *fiber.Ctx) error {
	var signInUser auth.SignInUser

	if err := ctx.BodyParser(&signInUser); err != nil {
		return err
	}

	header, err := c.authService.SignIn(&signInUser)
	if err != nil {
		zap.S().Debugf("%+v", err)
		return response.Error(ctx, 401, err)
	}

	ctx.Cookie(&fiber.Cookie{
		Name:     "sid",
		Value:    header,
		Path:     "/",
		HTTPOnly: true,
	})
	return response.New(ctx, 201, fiber.Map{})
}

// @Summary Handles user signout and ends the session.
// @Tags auth
// @Accept json
// @Produce json
// @Router /auth/signout [delete]
func (c *AuthController) SignOut(ctx *fiber.Ctx) error {
	cookie := ctx.Cookies("sid")
	if err := c.authService.SignOut(cookie); err != nil {
		return response.Error(ctx, 401, err)
	}

	ctx.Cookie(&fiber.Cookie{
		Name:     "sid",
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
	})
	return response.New(ctx, 200, fiber.Map{})
}

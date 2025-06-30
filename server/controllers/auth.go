package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
)

type AuthController struct {
	authUsecases domains.AuthUsecases
}

func NewAuthController(authUsecases domains.AuthUsecases) *AuthController {
	return &AuthController{
		authUsecases: authUsecases,
	}
}

// @Summary Returns the current authenticated user's info.
// @Tags auth
// @Accept json
// @Produce json
// @Router /auth/me [get]
func (*AuthController) Me(ctx *fiber.Ctx) error {
	return nil
}

// @Summary Handles user signin and begins the session.
// @Tags auth
// @Accept json
// @Produce json
// @Router /auth/signin [post]
func (*AuthController) SignIn(ctx *fiber.Ctx) error {
	return nil
}

// @Summary Handles user signout and ends the session.
// @Tags auth
// @Accept json
// @Produce json
// @Router /auth/signout [delete]
func (*AuthController) SignOut(ctx *fiber.Ctx) error {
	return nil
}

package controllers

import "github.com/gofiber/fiber/v2"

type UserController struct {
}

func NewUserController() *UserController {
	return &UserController{}
}

// @Summary Signs up user
// @Tags users
// @Accept json
// @Produce json
// @Param users body domains.CreateUser true "create user"
// @Router /users/sign-up [post]
func (*UserController) Create(ctx *fiber.Ctx) error {
	return nil
}

// @Summary Updates the user
// @Tags users
// @Accept json
// @Produce json
// @Param userId path string true "user id"
// @Param user body domains.UpdateUser true "update user"
// @Router /users/{userId} [patch]
func (*UserController) Update(ctx *fiber.Ctx) error {
	return nil
}

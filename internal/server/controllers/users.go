package controllers

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/internal/server/response"
	"github.com/teelyjc/classlab/pkgs/users"
)

type UserController struct {
	userService *users.UserService
}

func NewUserController(userService *users.UserService) *UserController {
	return &UserController{
		userService: userService,
	}
}

// @Summary Signs up user
// @Tags users
// @Accept json
// @Produce json
// @Param users body domains.CreateUser true "create user"
// @Router /users/signup [post]
func (c *UserController) Create(ctx *fiber.Ctx) error {
	var create users.CreateUser
	if err := ctx.BodyParser(&create); err != nil {
		return err
	}

	if err := c.userService.SignUp(&create); err != nil {
		fmt.Printf("%+v", err)
		return err
	}
	return response.New(ctx, 201, fiber.Map{})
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

func (*UserController) GetProfilePicture(ctx *fiber.Ctx) error {
	return nil
}

func (*UserController) GetProfile(ctx *fiber.Ctx) error {
	return nil
}

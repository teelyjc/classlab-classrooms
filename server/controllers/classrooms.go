package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab-students-platform/internal/validator"
	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/server/response"
	"github.com/teelyjc/classlab-students-platform/server/utils"
)

type ClassroomsController struct {
	classroomUsecases domains.ClassroomUsecases
	validator         *validator.Validator
}

func NewClassroomsController(validator *validator.Validator, classroomUsecases domains.ClassroomUsecases) *ClassroomsController {
	return &ClassroomsController{
		classroomUsecases: classroomUsecases,
		validator:         validator,
	}
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param options body domains.ClassroomCreateOptions false "Classroom Create Options"
// @Router /classrooms [post]
func (c *ClassroomsController) Create(ctx *fiber.Ctx) error {
	options := domains.ClassroomCreateOptions{}

	if err := utils.Bind(ctx, &options); err != nil {
		return err
	}

	if err := c.validator.Validate(&options); err != nil {
		return err
	}

	if err := c.classroomUsecases.Create(&options); err != nil {
		return err
	}

	return response.New(ctx, 201, nil)
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param offset path int false "Offset of classrooms"
// @Param limit path int false "Limitation of classrooms"
// @Router /classrooms [get]
func (c *ClassroomsController) List(ctx *fiber.Ctx) error {
	options := &domains.ListOptions{
		Offset: ctx.QueryInt("offset", 0),
		Limit:  ctx.QueryInt("limit", 25),
	}

	classrooms, err := c.classroomUsecases.List(options)
	if err != nil {
		return err
	}

	return response.New(ctx, 200, map[string]interface{}{
		"classrooms": classrooms,
	})
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param classroomId path string true "classroom id"
// @Router /classrooms/{classroomId} [get]
func (*ClassroomsController) Get(ctx *fiber.Ctx) error {
	return nil
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param classroomId path string true "classroom id"
// @Router /classrooms/{classroomId} [patch]
func (*ClassroomsController) Update(ctx *fiber.Ctx) error {
	return nil
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param classroomId path string true "classroom id"
// @Router /classrooms/{classroomId} [delete]
func (*ClassroomsController) Delete(ctx *fiber.Ctx) error {
	return nil
}

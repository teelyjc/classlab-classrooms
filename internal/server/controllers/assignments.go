package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/internal/server/middlewares"
	"github.com/teelyjc/classlab/internal/server/response"
	"github.com/teelyjc/classlab/internal/server/utils"
	"github.com/teelyjc/classlab/pkgs/assignments"
)

type AssignmentController struct {
	assignmentService *assignments.AssignmentService
}

func NewAssignmentController(assignmentService *assignments.AssignmentService) *AssignmentController {
	return &AssignmentController{
		assignmentService: assignmentService,
	}
}

func (c *AssignmentController) List(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	assignments, err := c.assignmentService.List(classroom.Id, &assignments.ListOptions{
		Limit:  25,
		Offset: 0,
	})
	if err != nil {
		return err
	}
	return response.New(ctx, 200, assignments)
}

func (c *AssignmentController) Create(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	assignment := &assignments.CreateAssignment{}

	var err error
	if err = utils.Bind(ctx, assignment); err != nil {
		return err
	}
	if err = c.assignmentService.Create(classroom.Id, assignment); err != nil {
		return err
	}
	return response.New(ctx, 201, fiber.Map{})
}

func (c *AssignmentController) Edit(ctx *fiber.Ctx) error {
	assignment := middlewares.GetAssignmentFromCtx(ctx)

	update := &assignments.UpdateAssignment{}
	if err := ctx.BodyParser(update); err != nil {
		return err
	}

	if err := c.assignmentService.Edit(assignment.ClassroomId, assignment.Id, update); err != nil {
		return err
	}

	return response.New(ctx, 200, fiber.Map{})
}

func (c *AssignmentController) Get(ctx *fiber.Ctx) error {
	assignment := middlewares.GetAssignmentFromCtx(ctx)
	return response.New(ctx, 200, assignment)
}

func (c *AssignmentController) Delete(ctx *fiber.Ctx) error {
	assignment := middlewares.GetAssignmentFromCtx(ctx)
	classroom := middlewares.GetClassroomFromCtx(ctx)

	if err := c.assignmentService.Delete(classroom.Id, assignment.Id); err != nil {
		return err
	}
	return response.New(ctx, 200, nil)
}

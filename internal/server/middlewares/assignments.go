package middlewares

import (
	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/pkgs/assignments"
	"github.com/teelyjc/classlab/pkgs/domains/errs"
)

const AssignmentLocalsCtx = "assignmentCtx"

func NewAssignmentMiddleware(assignmentService *assignments.AssignmentService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		var params struct {
			AssignmentId int `params:"assignmentId" json:"-"`
		}

		classroom := GetClassroomFromCtx(ctx)

		if err := ctx.ParamsParser(&params); err != nil {
			return errs.New(errs.ErrBadRequest, "cannot get params from request", err)
		}

		assignment, err := assignmentService.Get(classroom.Id, params.AssignmentId)
		if err != nil {
			return errs.New(errs.ErrBadRequest, "cannot get assignment", err)
		}

		ctx.Locals(AssignmentLocalsCtx, assignment)
		return ctx.Next()
	}
}

func GetAssignmentFromCtx(ctx *fiber.Ctx) *assignments.Assignment {
	return ctx.Locals(AssignmentLocalsCtx).(*assignments.Assignment)
}

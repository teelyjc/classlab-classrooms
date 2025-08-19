package middlewares

import (
	"github.com/gofiber/fiber/v2"

	"github.com/teelyjc/classlab/pkgs/classrooms"
	"github.com/teelyjc/classlab/pkgs/domains/errs"
)

const ClassroomLocalCtxKey = "classroomCtx"

func NewClassroomMiddleware(classroomService *classrooms.ClassroomService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		var params struct {
			ClassroomId int `params:"classroomId" json:"-"`
		}

		if err := ctx.ParamsParser(&params); err != nil {
			return errs.New(errs.ErrBadRequest, "cannot get params from request", err)
		}

		classroom, err := classroomService.Get(params.ClassroomId)
		if err != nil {
			return errs.New(errs.ErrBadRequest, "unable to get classroom", err)
		}

		if classroom == nil {
			return errs.New(errs.ErrNotFound, "classroom not found")
		}

		ctx.Locals(ClassroomLocalCtxKey, classroom)
		return ctx.Next()
	}
}

func GetClassroomFromCtx(ctx *fiber.Ctx) *classrooms.ShortInfoClassroom {
	return ctx.Locals(ClassroomLocalCtxKey).(*classrooms.ShortInfoClassroom)
}

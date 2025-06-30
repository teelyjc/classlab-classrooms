package utils

import (
	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab-students-platform/pkgs/domains/errs"
)

func Bind(ctx *fiber.Ctx, opt interface{}) error {
	if len(ctx.Body()) != 0 {
		if err := ctx.BodyParser(&opt); err != nil {
			return errs.New(errs.ErrParsingPayload, "error parse payload", err)
		}
	}

	return nil
}

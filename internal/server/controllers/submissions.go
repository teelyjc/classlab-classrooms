package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/internal/server/middlewares"
	"github.com/teelyjc/classlab/internal/server/response"
	"github.com/teelyjc/classlab/pkgs/submissions"
	"go.uber.org/zap"
)

type SubmissionController struct {
	submissionService *submissions.SubmissionService
}

func NewSubmissionController(
	submissionService *submissions.SubmissionService,
) *SubmissionController {
	return &SubmissionController{
		submissionService: submissionService,
	}
}

func (c *SubmissionController) Create(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	assignment := middlewares.GetAssignmentFromCtx(ctx)

	form, err := ctx.MultipartForm()
	if err != nil {
		zap.S().Error("error parse multipart", zap.Error(err))
		return err
	}

	files := form.File["assignments"]
	for _, file := range files {
		f, err := file.Open()
		if err != nil {
			return err
		}
		defer f.Close()

		if err := c.submissionService.UploadSubmission(classroom.Id, assignment.Id, file.Filename, f); err != nil {
			zap.S().Error("err upload files to s3", zap.Error(err))
			return err
		}
	}

	return response.New(ctx, 201, fiber.Map{
		"message": "OK",
	})
}

func (*SubmissionController) Update(ctx *fiber.Ctx) error {
	_ = middlewares.GetClassroomFromCtx(ctx)
	return nil
}

func (*SubmissionController) Delete(ctx *fiber.Ctx) error {
	_ = middlewares.GetClassroomFromCtx(ctx)
	return nil
}

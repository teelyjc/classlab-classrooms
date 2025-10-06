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
	user := middlewares.GetUserFromCtx(ctx)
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

		if err := c.submissionService.UploadSubmission(user.Id, classroom.Id, assignment.Id, file.Filename, f); err != nil {
			zap.S().Error("err upload files to s3", zap.Error(err))
			return err
		}
	}

	return response.New(ctx, 201, fiber.Map{
		"message": "OK",
	})
}

func (c *SubmissionController) Get(ctx *fiber.Ctx) error {
	var params struct {
		ClassroomId  int `params:"classroomId"`
		AssignmentId int `params:"assignmentId"`
		SubmissionId int `params:"submissionId"`
	}
	if err := ctx.ParamsParser(&params); err != nil {
		return err
	}

	submissionFile, err := c.submissionService.GetSubmissionAsFile(params.SubmissionId, params.AssignmentId, params.ClassroomId)
	if err != nil {
		return err
	}

	ctx.Set(fiber.HeaderContentType, "application/zip")
	ctx.Set(fiber.HeaderContentDisposition, "attachment; filename=\"submissions.zip\"")

	return ctx.SendStream(submissionFile)
}

func (c *SubmissionController) List(ctx *fiber.Ctx) error {
	assignment := middlewares.GetAssignmentFromCtx(ctx)

	submissions, err := c.submissionService.List(assignment.ClassroomId, assignment.Id)
	if err != nil {
		return err
	}

	return response.New(ctx, 200, submissions)
}

func (*SubmissionController) Update(ctx *fiber.Ctx) error {
	_ = middlewares.GetClassroomFromCtx(ctx)
	return nil
}

func (*SubmissionController) Delete(ctx *fiber.Ctx) error {
	_ = middlewares.GetClassroomFromCtx(ctx)
	return nil
}

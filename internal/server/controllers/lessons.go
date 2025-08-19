package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/internal/server/middlewares"
	"github.com/teelyjc/classlab/pkgs/lessons"
)

type LessonController struct {
	lessonService *lessons.LessonService
}

func NewLessonController(lessonService *lessons.LessonService) *LessonController {
	return &LessonController{
		lessonService: lessonService,
	}
}

func (*LessonController) List(ctx *fiber.Ctx) error {
	_ = middlewares.GetClassroomFromCtx(ctx)
	return nil
}

func (*LessonController) Stream(ctx *fiber.Ctx) error {
	_ = middlewares.GetClassroomFromCtx(ctx)
	return nil
}

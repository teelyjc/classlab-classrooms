package controllers

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/internal/server/middlewares"
	"github.com/teelyjc/classlab/internal/server/response"
	"github.com/teelyjc/classlab/pkgs/lessons"
)

type LessonController struct {
	lessonService *lessons.LessonService
	chunkSize     int64
}

func NewLessonController(lessonService *lessons.LessonService) *LessonController {
	return &LessonController{
		lessonService: lessonService,
		chunkSize:     25 * 1024 * 1024,
	}
}

func (c *LessonController) Create(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	type Metadata struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	var metadata Metadata

	file, err := ctx.MultipartForm()
	if err != nil {
		return err
	}

	if err := ctx.BodyParser(&metadata); err != nil {
		return err
	}

	files := file.File["attachment"]
	for _, file := range files {
		f, err := file.Open()
		if err != nil {
			return err
		}
		defer f.Close()

		classroomId := strconv.Itoa(classroom.Id)
		if err := c.lessonService.Upload(f, &lessons.LessonMetadata{
			ClassroomId: classroomId,
			Filename:    file.Filename,
			Title:       metadata.Title,
			Description: metadata.Description,
		}); err != nil {
			return err
		}
	}

	return response.New(ctx, 201, fiber.Map{
		"message": "lesson was uploaded successfully",
	})
}

func (c *LessonController) List(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	classroomId := strconv.Itoa(classroom.Id)
	lessons, err := c.lessonService.List(classroomId)
	if err != nil {
		return err
	}
	return response.New(ctx, 200, lessons)
}

func (c *LessonController) ListDocuments(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	classroomId := strconv.Itoa(classroom.Id)

	lessons, err := c.lessonService.ListDocument(classroomId)
	if err != nil {
		return err
	}
	return response.New(ctx, 200, lessons)
}

func (c *LessonController) GetDocumentById(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	classroomId := strconv.Itoa(classroom.Id)
	documentId := ctx.Params("documentId")

	document, err := c.lessonService.SendPdf(classroomId, documentId)
	if err != nil {
		return err
	}

	content, err := io.ReadAll(document)
	if err != nil {
		return err
	}

	ctx.Set(fiber.HeaderContentType, "application/pdf")
	return ctx.Send(content)
}

func (c *LessonController) DeleteLesson(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)

	var lessonId = ctx.Params("lessonId")

	classroomId := strconv.Itoa(classroom.Id)
	if err := c.lessonService.DeleteLessonById(lessonId, classroomId); err != nil {
		return err
	}

	return response.New(ctx, 200, fiber.Map{})
}

func (c *LessonController) UploadDocument(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)

	type Metadata struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	var metadata Metadata

	file, err := ctx.MultipartForm()
	if err != nil {
		return err
	}

	if err := ctx.BodyParser(&metadata); err != nil {
		return err
	}

	files := file.File["attachment"]
	for _, file := range files {
		f, err := file.Open()
		if err != nil {
			return err
		}
		defer f.Close()

		classroomId := strconv.Itoa(classroom.Id)
		if err := c.lessonService.UploadDocument(f, &lessons.LessonMetadata{
			ClassroomId: classroomId,
			Filename:    file.Filename,
			Title:       metadata.Title,
			Description: metadata.Description,
		}); err != nil {
			return err
		}
	}

	return response.New(ctx, 201, fiber.Map{
		"message": "document was uploaded successfully",
	})
}

func (c *LessonController) GetById(ctx *fiber.Ctx) error {
	lessonId := ctx.Params("lessonId")
	classroom := middlewares.GetClassroomFromCtx(ctx)
	classroomId := strconv.Itoa(classroom.Id)

	lesson, err := c.lessonService.Get(classroomId, lessonId)
	if err != nil {
		return err
	}

	return response.New(ctx, 200, lesson)
}

func (c *LessonController) Stream(ctx *fiber.Ctx) error {
	lessonId := ctx.Params("lessonId")
	classroom := middlewares.GetClassroomFromCtx(ctx)

	classroomId := strconv.Itoa(classroom.Id)
	lessonSource, err := c.lessonService.GetStreamKeyFromLessonId(classroomId, lessonId)
	if err != nil {
		return fmt.Errorf("cannot get stream key, %w", err)
	}

	objectInfo, err := c.lessonService.GetStreamInfo(lessonSource)
	if err != nil {
		return fmt.Errorf("cannot get stream info, %w", err)
	}

	rangeHeader := ctx.Get(fiber.HeaderRange)
	if rangeHeader == "" {
		var end int64 = c.chunkSize - 1
		if end >= objectInfo.ContentLength {
			end = objectInfo.ContentLength - 1
		}

		rangeHeaderValue := fmt.Sprintf("bytes=%d-%d", 0, end)
		object, contentRange, err := c.lessonService.StreamRange(rangeHeaderValue, lessonSource)
		if err != nil {
			return fmt.Errorf("cannot stream full content, %w", err)
		}
		ctx.Set(fiber.HeaderContentType, objectInfo.ContentType)
		ctx.Set(fiber.HeaderContentLength, strconv.FormatInt(objectInfo.ContentLength, 10))
		ctx.Set(fiber.HeaderContentRange, contentRange)
		ctx.Set(fiber.HeaderAcceptRanges, "bytes")

		return ctx.SendStream(object)
	}

	start, end, err := parseRangeHeader(rangeHeader, objectInfo.ContentLength)
	if err != nil {
		ctx.Set(fiber.HeaderContentRange, fmt.Sprintf("bytes */%d", objectInfo.ContentLength))
		return fmt.Errorf("invalid range")
	}

	if end-start+1 > c.chunkSize {
		end = start + c.chunkSize - 1
	}

	rangeHeaderValue := fmt.Sprintf("bytes=%d-%d", start, end)
	object, contentRange, err := c.lessonService.StreamRange(rangeHeaderValue, lessonSource)
	if err != nil {
		return fmt.Errorf("cannot stream with value, %w", err)
	}

	ctx.Set(fiber.HeaderContentType, objectInfo.ContentType)
	ctx.Set(fiber.HeaderContentLength, strconv.FormatInt(end-start+1, 10))
	ctx.Set(fiber.HeaderContentRange, contentRange)
	ctx.Set(fiber.HeaderAcceptRanges, "bytes")
	ctx.Status(206)

	return ctx.SendStream(object)
}

func parseRangeHeader(rangeHeader string, contentLength int64) (start, end int64, err error) {
	if !strings.HasPrefix(rangeHeader, "bytes=") {
		return 0, 0, fmt.Errorf("invalid range header format")
	}

	rangeSpec := strings.TrimPrefix(rangeHeader, "bytes=")

	// Handle different range formats
	if strings.Contains(rangeSpec, ",") {
		// Multiple ranges not supported for simplicity
		rangeSpec = strings.Split(rangeSpec, ",")[0]
	}

	parts := strings.Split(rangeSpec, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid range specification")
	}

	if parts[0] == "" && parts[1] == "" {
		return 0, 0, fmt.Errorf("invalid range specification")
	}

	if parts[0] == "" {
		// Suffix range: -500 (last 500 bytes)
		suffixLength, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid suffix range: %w", err)
		}
		start = contentLength - suffixLength
		end = contentLength - 1
	} else if parts[1] == "" {
		// Range from start to end: 500-
		start, err = strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid start range: %w", err)
		}
		end = contentLength - 1
	} else {
		// Full range: 500-999
		start, err = strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid start range: %w", err)
		}
		end, err = strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid end range: %w", err)
		}
	}

	// Validate ranges
	if start < 0 {
		start = 0
	}
	if end >= contentLength {
		end = contentLength - 1
	}
	if start > end {
		return 0, 0, fmt.Errorf("invalid range: start > end")
	}

	return start, end, nil
}

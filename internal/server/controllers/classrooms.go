package controllers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/teelyjc/classlab/internal/server/middlewares"
	"github.com/teelyjc/classlab/internal/server/response"
	"github.com/teelyjc/classlab/internal/server/utils"
	"github.com/teelyjc/classlab/internal/validator"
	"github.com/teelyjc/classlab/pkgs/classrooms"
)

type ClassroomsController struct {
	validator        *validator.Validator
	classroomService *classrooms.ClassroomService
}

func NewClassroomsController(
	validator *validator.Validator,
	classroomService *classrooms.ClassroomService,
) *ClassroomsController {
	return &ClassroomsController{
		validator:        validator,
		classroomService: classroomService,
	}
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param options body classrooms.CreateClassroom false "Classroom Create Options"
// @Router /classrooms [post]
func (c *ClassroomsController) Create(ctx *fiber.Ctx) error {
	options := classrooms.CreateClassroom{}
	user := middlewares.GetUserFromCtx(ctx)

	var err error
	if err = utils.Bind(ctx, &options); err != nil {
		return err
	}
	if err := c.validator.Validate(&options); err != nil {
		return err
	}
	if err = c.classroomService.Create(user.Id, &options); err != nil {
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
	user := middlewares.GetUserFromCtx(ctx)
	classrooms, err := c.classroomService.List(user.Id, &classrooms.ListOptions{
		Limit:  25,
		Offset: 0,
	})
	if err != nil {
		return err
	}

	return response.New(ctx, 200, classrooms)
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param classroomId path string true "classroom id"
// @Router /classrooms/{classroomId} [get]
func (c *ClassroomsController) Get(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	return response.New(ctx, 200, classroom)
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param code body string true "invitation code"
// @Router /classrooms/join [post]
func (c *ClassroomsController) JoinByInvitationCode(ctx *fiber.Ctx) error {
	user := middlewares.GetUserFromCtx(ctx)
	var invitation classrooms.JoinByInvitationCode
	if err := ctx.BodyParser(&invitation); err != nil {
		return err
	}

	if err := c.classroomService.JoinByInvitationCode(user.Id, invitation.Code); err != nil {
		return err
	}
	return response.New(ctx, 201, fiber.Map{})
}

func (c *ClassroomsController) RemoveParticipant(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	var params struct {
		participantId string `params:"participantId"`
	}

	if err := ctx.ParamsParser(&params); err != nil {
		return err
	}

	if err := c.classroomService.RemoveParticipant(classroom.Id, params.participantId); err != nil {
		return err
	}
	return response.New(ctx, 200, fiber.Map{})
}

func (c *ClassroomsController) GetInvitation(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	invitation, err := c.classroomService.GetInvitationByClassroomId(classroom.Id)
	if err != nil {
		return err
	}
	return response.New(ctx, 200, invitation)
}

func (c *ClassroomsController) ListParticipants(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	classroomId := strconv.Itoa(classroom.Id)

	participants, err := c.classroomService.ListParticipants(classroomId)
	if err != nil {
		return err
	}
	return response.New(ctx, 200, participants)
}

func (c *ClassroomsController) UpsertInvitation(ctx *fiber.Ctx) error {
	classroom := middlewares.GetClassroomFromCtx(ctx)
	if err := c.classroomService.UpsertInvitationByClassroomId(classroom.Id); err != nil {
		return err
	}
	return response.New(ctx, 201, fiber.Map{})
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param classroomId path string true "classroom id"
// @Router /classrooms/{classroomId} [patch]
func (c *ClassroomsController) Update(ctx *fiber.Ctx) error {
	classroomUpdate := &classrooms.ClassroomUpdate{}
	if err := ctx.BodyParser(classroomUpdate); err != nil {
		return err
	}

	if err := c.classroomService.UpdateClassroom(classroomUpdate); err != nil {
		return err
	}

	return nil
}

// @Tags classrooms
// @Accept json
// @Produce json
// @Param classroomId path string true "classroom id"
// @Router /classrooms/{classroomId} [delete]
func (c *ClassroomsController) Delete(ctx *fiber.Ctx) error {
	// classroom := middlewares.GetClassroomFromCtx(ctx)
	return nil
}

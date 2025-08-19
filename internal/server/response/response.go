package response

import (
	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   error       `json:"error,omitempty"`
}

func New(ctx *fiber.Ctx, status int, data interface{}) error {
	return ctx.Status(status).JSON(&Response{
		Success: true,
		Data:    data,
	})
}

func Error(ctx *fiber.Ctx, status int, err error) error {
	return ctx.Status(status).JSON(&Response{
		Success: false,
		Error:   err,
	})
}

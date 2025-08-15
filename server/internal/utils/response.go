package utils

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Response struct {
	Success   bool        `json:"success"`
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Errors    interface{} `json:"errors,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
	RequestID string      `json:"request_id"`
}

func SuccessResponse(c *fiber.Ctx, data interface{}, message string) error {
	return c.JSON(Response{
		Success:   true,
		Code:      fiber.StatusOK,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
	})
}

func ErrorResponse(c *fiber.Ctx, code int, message string, errors interface{}) error {
	return c.Status(code).JSON(Response{
		Success:   false,
		Code:      code,
		Message:   message,
		Errors:    errors,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
	})
}

func ValidationErrorResponse(c *fiber.Ctx, errors interface{}) error {
	return ErrorResponse(c, fiber.StatusBadRequest, "Validation failed", errors)
}

func UnauthorizedResponse(c *fiber.Ctx) error {
	return ErrorResponse(c, fiber.StatusUnauthorized, "Unauthorized", nil)
}

func NotFoundResponse(c *fiber.Ctx, message string) error {
	return ErrorResponse(c, fiber.StatusNotFound, message, nil)
}

func InternalServerErrorResponse(c *fiber.Ctx) error {
	return ErrorResponse(c, fiber.StatusInternalServerError, "Internal server error", nil)
}
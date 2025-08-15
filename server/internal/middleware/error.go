package middleware

import (
	"wavecho/server/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// ErrorHandler 全局错误处理器
func ErrorHandler(c *fiber.Ctx, err error) error {
	// 默认错误状态码
	code := fiber.StatusInternalServerError
	message := "内部服务器错误"

	// 检查是否是 Fiber 错误
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	// 根据错误类型设置状态码和消息
	switch {
	case fiber.IsError(err, fiber.StatusBadRequest):
		code = fiber.StatusBadRequest
		message = "请求参数错误"
	case fiber.IsError(err, fiber.StatusUnauthorized):
		code = fiber.StatusUnauthorized
		message = "未授权访问"
	case fiber.IsError(err, fiber.StatusForbidden):
		code = fiber.StatusForbidden
		message = "禁止访问"
	case fiber.IsError(err, fiber.StatusNotFound):
		code = fiber.StatusNotFound
		message = "资源不存在"
	case fiber.IsError(err, fiber.StatusConflict):
		code = fiber.StatusConflict
		message = "资源冲突"
	case fiber.IsError(err, fiber.StatusUnprocessableEntity):
		code = fiber.StatusUnprocessableEntity
		message = "请求无法处理"
	case fiber.IsError(err, fiber.StatusTooManyRequests):
		code = fiber.StatusTooManyRequests
		message = "请求过于频繁"
	}

	// 生成请求 ID
	requestID := utils.GenerateRequestID()

	// 返回错误响应
	return c.Status(code).JSON(fiber.Map{
		"success":   false,
		"code":      code,
		"message":   message,
		"error":     err.Error(),
		"timestamp": utils.GetCurrentTime(),
		"requestId": requestID,
	})
}

// NotFoundHandler 404 处理器
func NotFoundHandler(c *fiber.Ctx) error {
	requestID := utils.GenerateRequestID()
	
	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"success":   false,
		"code":      fiber.StatusNotFound,
		"message":   "路由不存在",
		"path":      c.Path(),
		"method":    c.Method(),
		"timestamp": utils.GetCurrentTime(),
		"requestId": requestID,
	})
}

package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"wavecho-server/internal/config"
	"wavecho-server/internal/utils"
)

func AuthRequired(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return utils.UnauthorizedResponse(c)
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return utils.UnauthorizedResponse(c)
		}

		claims, err := utils.ValidateToken(tokenParts[1], cfg.JWT.Secret)
		if err != nil {
			return utils.UnauthorizedResponse(c)
		}

		c.Locals("userID", claims.UserID)
		return c.Next()
	}
}

func OptionalAuth(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader != "" {
			tokenParts := strings.Split(authHeader, " ")
			if len(tokenParts) == 2 && tokenParts[0] == "Bearer" {
				claims, err := utils.ValidateToken(tokenParts[1], cfg.JWT.Secret)
				if err == nil {
					c.Locals("userID", claims.UserID)
				}
			}
		}
		return c.Next()
	}
}
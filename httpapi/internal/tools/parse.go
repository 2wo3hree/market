package tools

import (
	"github.com/gofiber/fiber/v2"
	errors "github.com/market/tools/pkg/helpers"

	"httpapi/internal/models"
)

const UserInfoKey = "user"

func GetUserInfoFromCtx(c *fiber.Ctx) (*models.User, int) {
	if item, ok := c.Locals(UserInfoKey).(*models.User); ok {
		return item, 0
	}
	return nil, errors.ForbiddenError
}

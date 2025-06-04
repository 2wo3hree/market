package middleware

import (
	"time"

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/helpers"
)

// Logging - логирует параметры запроса
func Logging(logger *zap.Logger) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
		start := time.Now()
		uuid := helpers.RandomUUID()

		defer func() {
			logger.Info("request", zap.String("method", c.Method()), zap.String("url", c.BaseURL()),
				zap.String("path", c.OriginalURL()), zap.Float64("duration", time.Since(start).Seconds()),
				zap.String("request uuid", uuid))
		}()
		return c.Next()
	}
}

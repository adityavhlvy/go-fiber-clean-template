package middleware

import (
	"time"

	"github.com/adityavhlvy/go-fiber-clean-template/internal/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"
)

func RequestLogger() fiber.Handler {
	logger := utils.GetLogger()

	return func(c fiber.Ctx) error {
		start := time.Now()
		path := c.Path()
		method := c.Method()

		// Process request
		err := c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get status code
		status := c.Response().StatusCode()

		// Create log event
		var event *zerolog.Event
		if status >= 500 {
			event = logger.Error()
		} else if status >= 400 {
			event = logger.Warn()
		} else {
			event = logger.Info()
		}

		// Add fields
		event.
			Str("method", method).
			Str("path", path).
			Int("status", status).
			Dur("latency", latency).
			Str("ip", c.IP()).
			Str("user_agent", c.Get("User-Agent")).
			Msg("incoming request")

		return err
	}
}

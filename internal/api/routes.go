package api

import (
	"github.com/gofiber/fiber/v3"
)

// Sets up routing rules and middleware for Fiber.
func RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	users := v1.Group("/users")
	users.Get("/", ListUsers)
}

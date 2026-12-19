package api

import "github.com/gofiber/fiber/v3"

// Sets up routing rules and middleware for Fiber.
func ConfigureFiberRoutes(app *fiber.App) {
	api := app.Group("/api")
	_ = api

	api.Get("hello", helloHandler)
}

func helloHandler(c fiber.Ctx) error {
	return c.SendString("Hello, world!")
}

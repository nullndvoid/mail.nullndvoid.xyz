package api

import (
	a "codeberg.org/nullndvoid/mail/internal/auth"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/csrf"
)

// Sets up routing rules and middleware for Fiber.
func ConfigureFiberRoutes(app *fiber.App) {
	app.Use(csrf.New(csrf.Config{
		Extractor: extractors.Chain(
			extractors.FromHeader("X-CSRF-Token"),
			extractors.FromForm("_csrf"),
		),
	}))

	auth := app.Group("/auth")

	auth.Get("callback", a.Callback)
	auth.Get("login", a.Login)
	auth.Post("logout", a.Logout)
}

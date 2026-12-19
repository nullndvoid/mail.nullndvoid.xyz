package web

import (
	a "codeberg.org/nullndvoid/mail/internal/auth"
	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(app *fiber.App) {
	auth := app.Group("/auth")

	auth.Get("/callback", a.Callback)
	auth.Get("/login", Login)
	auth.Post("/login", a.Login)
	auth.Post("/logout", a.Logout)

	app.Get("/", Index)
	app.Get("/logged_out", LoggedOut)
	app.Get("/users", Users)

}

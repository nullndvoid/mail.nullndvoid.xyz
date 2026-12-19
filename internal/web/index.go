package web

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
)

func Index(c fiber.Ctx) error {
	sess := session.FromContext(c)
	if sess == nil {
		return c.Status(fiber.StatusUnauthorized).SendString("No session found for user but was required!")
	}

	name := sess.Get("user_sub")
	return c.Render("pages/index", fiber.Map{
		"PageTitle": "Home",
		"Name":      name,
	}, "layouts/base")
}

func LoggedOut(c fiber.Ctx) error {
	return c.Render("pages/logged_out", fiber.Map{
		"PageTitle": "Logged out",
	}, "layouts/base")
}

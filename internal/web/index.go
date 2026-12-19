package web

import (
	"log"

	"codeberg.org/nullndvoid/mail/internal/api"
	"codeberg.org/nullndvoid/mail/internal/app"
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

func Users(c fiber.Ctx) error {
	a, err := app.FetchFromFiber(c)
	if err != nil {
		log.Printf("users: fetch app: %v", err)
		return c.Status(fiber.StatusBadGateway).SendString("Something went wrong trying to fetch users. Please try again in a moment.")
	}

	sub, ok := api.CurrentSub(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).SendString("unauthorised")
	}

	users, err := a.Users.GetAll(c.Context(), sub)
	if err != nil {
		log.Printf("users: cannot get all users: %v", err)
		return c.Status(fiber.StatusInternalServerError).SendString("Something went wrong fetching users. Please try again in a moment.")
	}

	return c.Render("pages/users", fiber.Map{
		"PageTitle": "Users",
		"Users":     users,
	}, "layouts/base")
}

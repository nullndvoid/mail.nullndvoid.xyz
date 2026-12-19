package web

import (
	"log"

	"github.com/gofiber/fiber/v3"

	a "codeberg.org/nullndvoid/mail/internal/app"
)

func Login(c fiber.Ctx) error {
	app, err := a.FetchFromFiber(c)
	if err != nil {
		log.Printf("callback: fetch app: %v", err)
		return c.Status(fiber.StatusBadGateway).SendString("Something went wrong trying to login. Please try again in a moment.")
	}

	cfg := app.Config

	return c.Render("pages/login", fiber.Map{
		"siteName":   cfg.Site.Name,
		"adminName":  cfg.Admin.Name,
		"adminEmail": cfg.Admin.Email,
	}, "layouts/base")
}

package api

import "github.com/gofiber/fiber/v3"

func CurrentSub(c fiber.Ctx) (string, bool) {
	sub, ok := c.Locals("UserSub").(string)
	return sub, ok && sub != ""
}

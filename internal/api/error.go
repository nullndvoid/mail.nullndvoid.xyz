package api

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"

	"codeberg.org/nullndvoid/mail/internal/service"
)

func apiError(c fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{"error": msg})
}

func handleServiceError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return apiError(c, fiber.StatusNotFound, "Not found")
	case errors.Is(err, service.ErrForbidden):
		return apiError(c, fiber.StatusForbidden, "Forbidden")
	case errors.Is(err, service.ErrConflict):
		return apiError(c, fiber.StatusConflict, "Already exists")
	case errors.Is(err, service.ErrInvalid):
		return apiError(c, fiber.StatusBadRequest, "Invalid input")
	default:
		log.Printf("internal error: %v", err)
		return apiError(c, fiber.StatusInternalServerError, "Internal error")
	}
}

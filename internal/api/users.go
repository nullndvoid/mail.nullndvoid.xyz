package api

import (
	"log"

	"codeberg.org/nullndvoid/mail/internal/app"
	"codeberg.org/nullndvoid/mail/internal/db/store"
	"github.com/gofiber/fiber/v3"
)

type userResponse struct {
	Sub         string `json:"sub"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

func toUserResponse(u store.User) userResponse {
	return userResponse{Sub: u.Sub, Username: u.Username, DisplayName: u.DisplayName}
}

func ListUsers(c fiber.Ctx) error {
	const errMsg = "Could not list users"

	application, err := app.FetchFromFiber(c)
	if err != nil {
		log.Printf("list users: fetch app: %v", err)
		return apiError(c, fiber.StatusInternalServerError, errMsg)
	}

	sub, ok := CurrentSub(c)
	if !ok {
		return apiError(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	users, err := application.Users.GetAll(c.Context(), sub)
	if err != nil {
		return handleServiceError(c, err)
	}

	out := make([]userResponse, len(users))
	for i, u := range users {
		out[i] = toUserResponse(u)
	}
	return c.JSON(out)
}

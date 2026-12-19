package app

import (
	"context"
	"database/sql"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gofiber/fiber/v3"
	"github.com/pkg/errors"
	"golang.org/x/oauth2"
)

type App struct {
	DB                 *sql.DB
	Fiber              *fiber.App
	OauthCfg           *oauth2.Config
	Verifier           *oidc.IDTokenVerifier
	EndSessionEndpoint string
	BaseURL            string
}

func NewApp(
	db *sql.DB,
	fiber *fiber.App,
	oauthConfig *oauth2.Config,
	verifier *oidc.IDTokenVerifier,
	endSessionEndpoint string,
	baseUrl string,
) *App {
	return &App{db, fiber, oauthConfig, verifier, endSessionEndpoint, baseUrl}
}

// Shuts the server down gracefully, respecting the deadline in ctx.
func (app *App) Shutdown(ctx context.Context) error {
	shutdownErr := make(chan error)
	go func() {
		if err := app.Fiber.Shutdown(); err != nil {
			shutdownErr <- errors.Wrap(err, "Failed to shutdown fiber server")
			return
		}

		shutdownErr <- nil
	}()

	// Wait for an error, if any.
	if err := <-shutdownErr; err != nil {
		return err
	}

	err := app.DB.Close()
	if err != nil {
		return errors.Wrap(err, "Failed to close DB")
	}

	return nil
}

// Helper function to fetch the current state from Fiber.
func FetchFromFiber(c fiber.Ctx) (*App, error) {
	app, ok := fiber.GetState[*App](c.App().State(), "parent")
	if !ok {
		return nil, errors.New("Could not fetch app state. This should not happen!")
	}

	return app, nil
}

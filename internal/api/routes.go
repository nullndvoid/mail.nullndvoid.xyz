package api

import (
	"log"
	"strings"

	a "codeberg.org/nullndvoid/mail/internal/auth"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/gofiber/fiber/v3/middleware/session"
)

var publicPaths = map[string]bool{
	"/auth/login":    true,
	"/auth/callback": true,
	"/logged_out":    true,
	"/healthz":       true,
}

func RequireAuth(c fiber.Ctx) error {
	p := c.Path()
	if publicPaths[p] || strings.HasPrefix(p, "/static/") {
		return c.Next()
	}

	sess := session.FromContext(c)
	if sess != nil {
		if sub, _ := sess.Get("user_sub").(string); sub != "" {
			return c.Next()
		}
	}

	if c.Method() != fiber.MethodGet || strings.HasPrefix(p, "/api/") {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	if sess != nil && strings.Contains(c.Get("Accept"), "text/html") {
		sess.Set("auth_redirect_path", c.OriginalURL())
	}

	return c.Redirect().To("/auth/login")
}

// Sets up routing rules and middleware for Fiber.
func ConfigureFiberRoutes(app *fiber.App) {
	app.Use(csrf.New(csrf.Config{
		Extractor: extractors.Chain(
			extractors.FromHeader("X-CSRF-Token"),
			extractors.FromForm("_csrf"),
		),
		ErrorHandler: func(c fiber.Ctx, err error) error {
			log.Printf("csrf: %v", err)
			return c.Status(fiber.StatusForbidden).SendString("Forbidden")
		},
	}))

	app.Use(func(c fiber.Ctx) error {
		c.Locals("Csrf", csrf.TokenFromContext(c))

		if sess := session.FromContext(c); sess != nil {
			if sub, _ := sess.Get("user_sub").(string); sub != "" {
				c.Locals("Authenticated", true)
				c.Locals("UserSub", sub)
			}

			if username, _ := sess.Get("user_name").(string); username != "" {
				c.Locals("UserName", username)
			}
		}

		return c.Next()
	})

	app.Use(RequireAuth)

	auth := app.Group("/auth")

	auth.Get("/callback", a.Callback)
	auth.Get("/login", a.Login)
	auth.Post("/logout", a.Logout)

	app.Get("/", Index)
	app.Get("/logged_out", LoggedOut)

	v1 := app.Group("/api/v1")
	users := v1.Group("/users")
	users.Get("/", ListUsers)
}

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

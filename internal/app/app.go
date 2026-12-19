package app

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"codeberg.org/nullndvoid/mail/internal"
	"codeberg.org/nullndvoid/mail/internal/db"
	"codeberg.org/nullndvoid/mail/internal/db/store"
	"codeberg.org/nullndvoid/mail/internal/service"
	"codeberg.org/nullndvoid/mail/templates"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/storage/valkey"
	"github.com/gofiber/template/html/v3"
	"github.com/pkg/errors"
	"golang.org/x/oauth2"
)

type App struct {
	DB                 *sql.DB
	Fiber              *fiber.App
	Users              *service.Users
	OauthCfg           *oauth2.Config
	Verifier           *oidc.IDTokenVerifier
	EndSessionEndpoint string
	// Trailing slashes are dropped.
	BaseURL string
}

func newApp(
	db *sql.DB,
	fiber *fiber.App,
	oauthConfig *oauth2.Config,
	verifier *oidc.IDTokenVerifier,
	endSessionEndpoint string,
	baseUrl string,
) *App {
	q := store.New(db)
	return &App{
		db,
		fiber,
		service.NewUsers(q),
		oauthConfig,
		verifier,
		endSessionEndpoint,
		baseUrl,
	}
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

// Sets up the server or returns an error if something failed on initialisation.
// Does not start the server, such that required state can be set up before listening.
// This is ("parent", *app.App).
//
// Setup routes after calling this.
// api.ConfigureFiberRoutes(fiberApp)
func New() (*App, error) {
	log.Println("Server initialising...")

	dbUri := os.Getenv("DATABASE_URI")
	if dbUri == "" {
		log.Printf("Please set DATABASE_URI!")
		return nil, errors.New("Please set DATABASE_URI")
	}

	dsn := "file:" + dbUri + "?_foreign_keys=on&_journal_mode=DELETE&_busy_timeout=5000"

	log.Printf("Opening database at %s", dsn)

	conn, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, errors.Wrap(err, "Failed to open DB")
	}

	if err := conn.Ping(); err != nil {
		return nil, errors.Wrap(err, "Failed to connect to DB")
	}

	if err := os.Chmod(dbUri, 0o660); err != nil {
		return nil, errors.Wrap(err, "Failed to make DB group-writable")
	}

	if err := db.InitSchema(conn); err != nil {
		return nil, errors.Wrap(err, "Could not apply schemas to DB")
	}

	var engine *html.Engine
	if os.Getenv("ENVIRONMENT") == "dev" {
		engine = html.New("./templates", ".html")
		engine.Reload(true)
	} else {
		engine = html.NewFileSystem(http.FS(templates.FS), ".html")
	}

	fiberApp := fiber.New(fiber.Config{
		// We are sat behind a reverse proxy.
		TrustProxy: true,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Private: true,
		},
		Views:             engine,
		PassLocalsToViews: true,
	})

	storage := valkey.New(valkey.Config{
		URL: "redis://valkey:6379",
	})

	fiberApp.Use(session.New(session.Config{
		Storage:         storage,
		CookieSecure:    true,  // HTTPS only
		CookieHTTPOnly:  true,  // Prevent XSS
		CookieSameSite:  "Lax", // CSRF protection
		IdleTimeout:     internal.DefaultSessionIdleTimeout,
		AbsoluteTimeout: internal.DefaultSessionAbsoluteTimeout,
		Extractor:       extractors.FromCookie("__Host-session_id"),
	}))

	provider, err := oidc.NewProvider(context.TODO(), os.Getenv("OIDC_ISSUER"))
	if err != nil {
		return nil, errors.Wrap(err, "OIDC discovery failed")
	}

	redirect_url, set := os.LookupEnv("OAUTH2_REDIRECT_URL")
	if !set {
		redirect_url = internal.DefaultOauthRedirectURL
	}

	oauthCfg := &oauth2.Config{
		ClientID:     os.Getenv("OIDC_CLIENT_ID"),
		ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
		RedirectURL:  redirect_url,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: oauthCfg.ClientID})

	var disc struct {
		EndSessionEndpoint string `json:"end_session_endpoint"`
	}
	if err := provider.Claims(&disc); err != nil {
		return nil, errors.Wrap(err, "Could not fetch end session endpoint from IDP.")
	}

	baseUrl, set := os.LookupEnv("BASE_URL")
	if !set {
		return nil, errors.New("BASE_URL was not set!")
	}
	if _, err := url.Parse(baseUrl); err != nil {
		return nil, errors.Wrap(err, "Invalid BASE_URL.")
	}
	baseUrl = strings.TrimSuffix(baseUrl, "/")

	return newApp(
		conn,
		fiberApp,
		oauthCfg,
		verifier,
		disc.EndSessionEndpoint,
		baseUrl,
	), nil
}

func Run(srv *App, addr string) {
	srv.Fiber.State().Set("parent", srv)

	log.Printf("Starting server on address %s", addr)

	go func() {
		if err := srv.Fiber.Listen(addr); err != nil {
			err := errors.Wrap(err, "Failed to start fiber server")

			log.Println(err)
		}
	}()
}

// Helper function to fetch the current state from Fiber.
func FetchFromFiber(c fiber.Ctx) (*App, error) {
	app, ok := fiber.GetState[*App](c.App().State(), "parent")
	if !ok {
		return nil, errors.New("Could not fetch app state. This should not happen!")
	}

	return app, nil
}

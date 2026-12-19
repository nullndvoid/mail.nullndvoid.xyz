package main

import (
	"context"
	"database/sql"
	"log"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/storage/valkey"
	"golang.org/x/oauth2"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"github.com/pkg/errors"

	"codeberg.org/nullndvoid/mail/internal/api"
	"codeberg.org/nullndvoid/mail/internal/app"
	"codeberg.org/nullndvoid/mail/internal/db"
)

const (
	// How long the program should wait before shutdown.
	DefaultShutdownTimeoutSeconds = 30

	// The default fiber server address to set if not given in environment.
	DefaultServerAddress = ":3000"

	DefaultSessionIdleTimeout     = 30 * time.Minute
	DefaultSessionAbsoluteTimeout = 24 * time.Hour

	// Override with OAUTH2_REDIRECT_URL
	DefaultOauthRedirectURL = "https://mail.docker.localhost/auth/callback"
)

// Set by the compiler for logging purposes.
var version = "dev"

// Sets up the server or returns an error if something failed on initialisation.
// Does not start the server, such that required state can be set up before listening.
// This is ("parent", *app.App).
func makeServer() (*app.App, error) {
	log.Printf("mail.nullndvoid.xyz %s starting...", version)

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

	fiberApp := fiber.New()
	storage := valkey.New(valkey.Config{
		URL: "redis://valkey:6379",
	})

	fiberApp.Use(session.New(session.Config{
		Storage:         storage,
		CookieSecure:    true,  // HTTPS only
		CookieHTTPOnly:  true,  // Prevent XSS
		CookieSameSite:  "Lax", // CSRF protection
		IdleTimeout:     DefaultSessionIdleTimeout,
		AbsoluteTimeout: DefaultSessionAbsoluteTimeout,
		Extractor:       extractors.FromCookie("__Host-session_id"),
	}))

	api.ConfigureFiberRoutes(fiberApp)

	provider, err := oidc.NewProvider(context.TODO(), os.Getenv("OIDC_ISSUER"))
	if err != nil {
		return nil, errors.Wrap(err, "OIDC discovery failed")
	}

	redirect_url, set := os.LookupEnv("OAUTH2_REDIRECT_URL")
	if !set {
		redirect_url = DefaultOauthRedirectURL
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

	return app.NewApp(
		conn,
		fiberApp,
		oauthCfg,
		verifier,
		disc.EndSessionEndpoint,
		baseUrl,
	), nil
}

func main() {
	if err := godotenv.Load(".env"); err != nil {
		if os.Getenv("SUPPRESS_DOTENV_ERROR") == "" {
			log.Printf("Could not load .env: %s.", err)
		}
	}

	addr := os.Getenv("SERVER_ADDRESS")
	if addr == "" {
		log.Printf("Got no value for SERVER_ADDRESS. Defaulting to %s", DefaultServerAddress)
		addr = DefaultServerAddress
	}

	srv, err := makeServer()
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}

	srv.Fiber.State().Set("parent", srv)
	go func() {
		if err := srv.Fiber.Listen(addr); err != nil {
			err := errors.Wrap(err, "Failed to start fiber server")

			log.Println(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGHUP,
		syscall.SIGQUIT)

	<-quit

	shutdownTimeoutSecs := DefaultShutdownTimeoutSeconds
	shutdownTimeoutStr, set := os.LookupEnv("SHUTDOWN_TIMEOUT_SECS")
	shutdownTimeoutRaw, err := strconv.Atoi(shutdownTimeoutStr)

	if err == nil {
		shutdownTimeoutSecs = shutdownTimeoutRaw
	} else if set {
		log.Printf("Invalid SHUTDOWN_TIMEOUT_SECS. Defaulting shutdown timeout to %d seconds",
			DefaultShutdownTimeoutSeconds)
	}

	log.Printf("Shutting down server... (timeout %ds)", shutdownTimeoutSecs)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(shutdownTimeoutSecs)*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown failed: %s", err)
		os.Exit(1)
	}
}

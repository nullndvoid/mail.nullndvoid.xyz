package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"github.com/pkg/errors"

	repo "codeberg.org/nullndvoid/mail/db"
)

// How long the program should wait before shutdown.
const DefaultShutdownTimeoutSeconds = 30

// The default fiber server address to set if not given in environment.
const DefaultServerAddress = ":3000"

// Set by the compiler for logging purposes.
var version = "dev"

type App struct {
	db    *sql.DB
	fiber *fiber.App
}

// Sets up routing rules and middleware for Fiber.
func configureFiberRoutes(app *fiber.App) {
	api := app.Group("/api")
	_ = api
}

// Starts the server or returns an error if something failed on initialisation.
func startServer(addr string) (*App, error) {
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

	if err := repo.InitSchema(conn); err != nil {
		return nil, errors.Wrap(err, "Could not apply schemas to DB")
	}

	app := fiber.New()

	configureFiberRoutes(app)

	go func() {
		if err := app.Listen(addr); err != nil {
			err := errors.Wrap(err, "Failed to start fiber server")

			log.Println(err)
		}
	}()

	return &App{conn, app}, nil
}

// Shuts the server down gracefully, respecting the deadline in ctx.
func (app *App) Shutdown(ctx context.Context) error {
	shutdownErr := make(chan error)
	go func() {
		if err := app.fiber.Shutdown(); err != nil {
			shutdownErr <- errors.Wrap(err, "Failed to shutdown fiber server")
			return
		}

		shutdownErr <- nil
	}()

	// Wait for an error, if any.
	if err := <-shutdownErr; err != nil {
		return err
	}

	err := app.db.Close()
	if err != nil {
		return errors.Wrap(err, "Failed to close DB")
	}

	return nil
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

	srv, err := startServer(addr)
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}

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

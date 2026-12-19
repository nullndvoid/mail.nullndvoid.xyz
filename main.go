package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"codeberg.org/nullndvoid/mail/internal"
	"codeberg.org/nullndvoid/mail/internal/api"
	"codeberg.org/nullndvoid/mail/internal/app"
	"codeberg.org/nullndvoid/mail/internal/web"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

// Set by the compiler for logging purposes.
var version = "dev"

func main() {
	if err := godotenv.Load(".env"); err != nil {
		if os.Getenv("SUPPRESS_DOTENV_ERROR") == "" {
			log.Printf("Could not load .env: %s.", err)
		}
	}

	addr := os.Getenv("SERVER_ADDRESS")
	if addr == "" {
		log.Printf("Got no value for SERVER_ADDRESS. Defaulting to %s", internal.DefaultServerAddress)
		addr = internal.DefaultServerAddress
	}

	log.Printf("Starting mail v%s...", version)
	srv, err := app.New()
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	api.RegisterRoutes(srv.Fiber)
	web.RegisterRoutes(srv.Fiber)
	app.Run(srv, addr)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGHUP,
		syscall.SIGQUIT)

	<-quit

	shutdownTimeoutSecs := internal.DefaultShutdownTimeoutSeconds
	shutdownTimeoutStr, set := os.LookupEnv("SHUTDOWN_TIMEOUT_SECS")
	shutdownTimeoutRaw, err := strconv.Atoi(shutdownTimeoutStr)

	if err == nil {
		shutdownTimeoutSecs = shutdownTimeoutRaw
	} else if set {
		log.Printf("Invalid SHUTDOWN_TIMEOUT_SECS. Defaulting shutdown timeout to %d seconds",
			internal.DefaultShutdownTimeoutSeconds)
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

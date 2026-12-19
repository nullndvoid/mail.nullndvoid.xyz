package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"codeberg.org/nullndvoid/mail/internal/api"
	"codeberg.org/nullndvoid/mail/internal/app"
	"codeberg.org/nullndvoid/mail/internal/config"
	"codeberg.org/nullndvoid/mail/internal/web"
)

// Set by the compiler for logging purposes.
var version = "dev"

func main() {
	path := os.Getenv("MAIL_CONFIG")
	if path == "" {
		path = "config.toml"
	}
	cfg, err := config.Load(path)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Starting mail v%s...", version)

	srv, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	api.RegisterRoutes(srv.Fiber)
	web.RegisterRoutes(srv.Fiber)

	app.Run(srv, cfg.Server.Address)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGHUP,
		syscall.SIGQUIT)

	<-quit

	shutdownTimeoutSecs := cfg.Server.ShutdownTimeout.Std()
	log.Printf("Shutting down server... (timeout %ds)", shutdownTimeoutSecs)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(shutdownTimeoutSecs)*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %s", err)
	}
}

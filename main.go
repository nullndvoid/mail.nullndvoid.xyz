package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"codeberg.org/nullndvoid/mail/internal/api"
	"codeberg.org/nullndvoid/mail/internal/app"
	"codeberg.org/nullndvoid/mail/internal/config"
	"codeberg.org/nullndvoid/mail/internal/web"
)

// Set by the compiler for logging purposes.
var version = ""

func main() {
	buildVersion := buildVersion()
	log.Printf("This is mail v%s", buildVersion)

	path := os.Getenv("MAIL_CONFIG")
	if path == "" {
		path = "config.toml"
	}
	cfg, err := config.Load(path)
	if err != nil {
		log.Fatal(err)
	}

	application, err := app.New(cfg, buildVersion)
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	api.RegisterMiddleware(application.Fiber, buildVersion)
	api.RegisterRoutes(application.Fiber)
	web.RegisterRoutes(application.Fiber)

	app.Run(application, cfg.Server.Address)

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

	if err := application.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %s", err)
	}
}

// Uses tagged version, 'dirty' version, falls back to just dev
// if no VCS information is present or in the binary.
func buildVersion() string {
	if version != "" {
		return version
	}

	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}

	if v := bi.Main.Version; v != "" && v != "(devel)" {
		return v
	}

	var rev, modified string
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	if len(rev) >= 7 {
		v := "dev-" + rev[:7]
		if modified == "true" {
			v += "-dirty"
		}
		return v
	}

	return "dev"
}

package internal

import "time"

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

package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/mail"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/caarlos0/env/v11"
)

type Duration time.Duration

func (d *Duration) UnmarshalText(b []byte) error {
	v, err := time.ParseDuration(strings.TrimSpace(string(b)))
	if err != nil {
		return err
	}
	*d = Duration(v)
	return nil
}

func (d Duration) Std() time.Duration { return time.Duration(d) }

type Config struct {
	Env string `toml:"-" env:"ENVIRONMENT"`

	Site struct {
		Name    string `toml:"name" env:"SITE_NAME"`
		BaseURL string `toml:"base_url" env:"BASE_URL"`
	} `toml:"site"`

	Admin struct {
		Name  string `toml:"name" env:"ADMIN_NAME"`
		Email string `toml:"email" env:"ADMIN_EMAIL"`
	} `toml:"admin"`

	Server struct {
		Address         string   `toml:"address" env:"SERVER_ADDRESS"`
		ShutdownTimeout Duration `toml:"shutdown_timeout" env:"SHUTDOWN_TIMEOUT"`
	} `toml:"server"`

	Database struct {
		Path string `toml:"path" env:"DATABASE_PATH"`
	} `toml:"database"`

	Auth struct {
		Issuer           string `toml:"issuer" env:"OIDC_ISSUER"`
		ClientID         string `toml:"client_id" env:"OIDC_CLIENT_ID"`
		ClientSecret     string `toml:"-" env:"OIDC_CLIENT_SECRET"`
		ClientSecretFile string `toml:"client_secret_file" env:"OIDC_CLIENT_SECRET_FILE"`
	} `toml:"auth"`
}

func (c *Config) IsDev() bool { return strings.EqualFold(c.Env, "dev") }
func (c *Config) RedirectURL() string {
	return strings.TrimRight(c.Site.BaseURL, "/") + "/auth/callback"
}

func defaults() *Config {
	c := &Config{}
	c.Site.Name = "Mail"
	c.Server.Address = ":3000"
	c.Server.ShutdownTimeout = Duration(10 * time.Second)
	c.Database.Path = "/data/main.db"

	return c
}

func Load(path string) (*Config, error) {
	cfg := defaults()
	md, err := toml.DecodeFile(path, cfg)
	switch {
	// We can find them via environment it seems.
	case errors.Is(err, fs.ErrNotExist):
		log.Println("config file not found, using environment instead")
	case err != nil:
		return nil, fmt.Errorf("config: read %s: %w", path, err)

	default:
		// Catch incorrect keys.
		if un := md.Undecoded(); len(un) > 0 {
			keys := make([]string, len(un))
			for i, k := range un {
				keys[i] = k.String()
			}
			return nil, fmt.Errorf("config: unknown keys in %s: %s", path, strings.Join(keys, ", "))
		}
	}

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config: environment: %w", err)
	}

	if err := cfg.resolveSecrets(); err != nil {
		return nil, err
	}

	cfg.Site.BaseURL = strings.TrimRight(cfg.Site.BaseURL, "/")

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	var errs []error
	issue := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("config: "+format, args...))
	}

	checkUrl := func(name, v string) {
		if v == "" {
			issue("%s is required", name)
			return
		}

		u, err := url.Parse(v)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			issue("%s must be an absolute https url, got %q", name, v)
		}
	}

	checkUrl("site.base_url (BASE_URL)", c.Site.BaseURL)
	checkUrl("auth.issuer (OIDC_ISSUER)", c.Auth.Issuer)

	if c.Auth.ClientID == "" {
		issue("auth.client_id (OIDC_CLIENT_ID) is required")
	}

	if c.Auth.ClientSecret == "" {
		issue("auth.client_secret (OIDC_CLIENT_SECRET or OIDC_CLIENT_SECRET_FILE) is required")
	}

	if c.Database.Path == "" {
		issue("database.path (DATABASE_PATH) is required")
	}

	if c.Server.Address == "" {
		issue("server.address (SERVER_ADDRESS) is required")
	}

	if c.Server.ShutdownTimeout.Std() <= 0 {
		issue("server.shutdown_timeout (SHUTDOWN_TIMEOUT) must be greater than zero")
	}

	if c.Admin.Email != "" {
		if _, err := mail.ParseAddress(c.Admin.Email); err != nil {
			issue("admin.email (ADMIN_EMAIL) is not a valid email address: %q", c.Admin.Email)
		}
	}

	return errors.Join(errs...)
}

func (c *Config) resolveSecrets() error {
	a := &c.Auth
	switch {
	case a.ClientSecret != "" && a.ClientSecretFile != "":
		return errors.New("config: set only one of OIDC_CLIENT_SECRET and client_secret_file")
	case a.ClientSecretFile != "":
		b, err := os.ReadFile(a.ClientSecretFile)
		if err != nil {
			return fmt.Errorf("config: read client_secret_file: %w", err)
		}
		a.ClientSecret = strings.TrimSpace(string(b))
	}
	return nil
}

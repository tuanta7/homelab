// Package config loads settings from the environment, optionally seeded
// from a .env file in the working directory.
package config

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	ListenAddr            string `envconfig:"LISTEN_ADDR" default:":3000"`
	OIDCIssuer            string `envconfig:"OIDC_ISSUER" default:"http://192.168.1.37:8081/realms/homelab"`
	OIDCClientID          string `envconfig:"OIDC_CLIENT_ID" default:"mockservice"`
	OIDCClientSecret      string `envconfig:"OIDC_CLIENT_SECRET" required:"true"` // Keycloak: Clients > mockservice > Credentials
	RedirectURL           string `envconfig:"REDIRECT_URL" default:"http://localhost:3000/callback"`
	PostLogoutRedirectURL string `envconfig:"POST_LOGOUT_REDIRECT_URL" default:"http://localhost:3000/"`
}

// Load reads .env (if present) and then the environment. Variables already
// set in the environment win over .env.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

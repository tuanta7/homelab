// Package auth implements the OIDC Authorization Code flow (with PKCE)
// against Keycloak, on top of Fiber's session middleware.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"golang.org/x/oauth2"
)

// Session keys.
const (
	keyState    = "oidc_state"
	keyNonce    = "oidc_nonce"
	keyVerifier = "oidc_verifier"
	keyUser     = "user"
	keyIDToken  = "id_token"
)

// User is what the app keeps in the session after a successful login.
type User struct {
	Subject  string
	Username string
	Email    string
	Roles    []string
	Claims   string // all ID token claims, pretty-printed JSON
}

func init() {
	// Session data is gob-encoded; custom types must be registered.
	gob.Register(User{})
}

type Config struct {
	Issuer                string
	ClientID              string
	ClientSecret          string
	RedirectURL           string
	PostLogoutRedirectURL string
}

type Client struct {
	cfg           Config
	oauth2        oauth2.Config
	verifier      *oidc.IDTokenVerifier
	endSessionURL string
}

// New discovers the provider from {issuer}/.well-known/openid-configuration.
func New(ctx context.Context, cfg Config) (*Client, error) {
	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC provider %q: %w", cfg.Issuer, err)
	}

	var extra struct {
		EndSessionEndpoint string `json:"end_session_endpoint"`
	}
	if err := provider.Claims(&extra); err != nil {
		return nil, fmt.Errorf("read provider metadata: %w", err)
	}

	return &Client{
		cfg: cfg,
		oauth2: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
		},
		verifier:      provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		endSessionURL: extra.EndSessionEndpoint,
	}, nil
}

// Login starts the flow: it remembers state, nonce and the PKCE verifier in
// the session, then sends the browser to Keycloak's authorization endpoint.
func (cl *Client) Login(c fiber.Ctx) error {
	state, err := randomString()
	if err != nil {
		return err
	}
	nonce, err := randomString()
	if err != nil {
		return err
	}
	verifier := oauth2.GenerateVerifier()

	sess := session.FromContext(c)
	sess.Set(keyState, state)
	sess.Set(keyNonce, nonce)
	sess.Set(keyVerifier, verifier)

	authURL := cl.oauth2.AuthCodeURL(state,
		oidc.Nonce(nonce),
		oauth2.S256ChallengeOption(verifier),
	)
	return c.Redirect().To(authURL)
}

// Callback receives ?code&state from Keycloak, exchanges the code for tokens
// over the back channel and verifies the ID token.
func (cl *Client) Callback(c fiber.Ctx) error {
	sess := session.FromContext(c)
	wantState, _ := sess.Get(keyState).(string)
	nonce, _ := sess.Get(keyNonce).(string)
	verifier, _ := sess.Get(keyVerifier).(string)
	// One-time values: never reuse them, whatever the outcome.
	sess.Delete(keyState)
	sess.Delete(keyNonce)
	sess.Delete(keyVerifier)

	if e := c.Query("error"); e != "" {
		return fiber.NewError(fiber.StatusUnauthorized, fmt.Sprintf("login failed: %s: %s", e, c.Query("error_description")))
	}
	if wantState == "" || c.Query("state") != wantState {
		return fiber.NewError(fiber.StatusBadRequest, "invalid state")
	}

	ctx := c.Context()
	token, err := cl.oauth2.Exchange(ctx, c.Query("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "code exchange failed: "+err.Error())
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return fiber.NewError(fiber.StatusBadGateway, "no id_token in token response")
	}
	idToken, err := cl.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "invalid id_token: "+err.Error())
	}
	if idToken.Nonce != nonce {
		return fiber.NewError(fiber.StatusUnauthorized, "invalid nonce")
	}

	var claims struct {
		PreferredUsername string   `json:"preferred_username"`
		Email             string   `json:"email"`
		Roles             []string `json:"roles"` // from the "User Realm Role" client mapper
	}
	if err := idToken.Claims(&claims); err != nil {
		return err
	}
	var all map[string]any
	if err := idToken.Claims(&all); err != nil {
		return err
	}
	pretty, _ := json.MarshalIndent(all, "", "  ")

	// New session ID after login, against session fixation.
	if err := sess.Regenerate(); err != nil {
		return err
	}
	sess.Set(keyUser, User{
		Subject:  idToken.Subject,
		Username: claims.PreferredUsername,
		Email:    claims.Email,
		Roles:    claims.Roles,
		Claims:   string(pretty),
	})
	sess.Set(keyIDToken, rawIDToken)

	return c.Redirect().To("/")
}

// Logout ends the local session and the Keycloak SSO session
// (RP-initiated logout).
func (cl *Client) Logout(c fiber.Ctx) error {
	sess := session.FromContext(c)
	idToken, _ := sess.Get(keyIDToken).(string)
	if err := sess.Destroy(); err != nil {
		return err
	}

	if cl.endSessionURL == "" || idToken == "" {
		return c.Redirect().To("/")
	}
	q := url.Values{}
	q.Set("id_token_hint", idToken)
	q.Set("post_logout_redirect_uri", cl.cfg.PostLogoutRedirectURL)
	return c.Redirect().To(cl.endSessionURL + "?" + q.Encode())
}

func randomString() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

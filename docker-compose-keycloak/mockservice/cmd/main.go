package main

import (
	"context"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/template/html/v2"

	"mockservice/internal/auth"
	"mockservice/internal/config"
	"mockservice/web"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	oidcClient, err := auth.New(ctx, auth.Config{
		Issuer:                cfg.OIDCIssuer,
		ClientID:              cfg.OIDCClientID,
		ClientSecret:          cfg.OIDCClientSecret,
		RedirectURL:           cfg.RedirectURL,
		PostLogoutRedirectURL: cfg.PostLogoutRedirectURL,
	})
	if err != nil {
		log.Fatal(err)
	}

	views, err := fs.Sub(web.Views, "views")
	if err != nil {
		log.Fatal(err)
	}

	app := fiber.New(fiber.Config{
		Views: html.NewFileSystem(http.FS(views), ".html"),
	})
	app.Use(logger.New())
	app.Use(session.New(session.Config{
		CookieHTTPOnly: true,
		CookieSameSite: "Lax", // the redirect back from Keycloak is a top-level GET, so Lax still sends the cookie
		IdleTimeout:    30 * time.Minute,
	}))

	app.Get("/", func(c fiber.Ctx) error {
		user, ok := auth.CurrentUser(c)
		return c.Render("index", fiber.Map{"LoggedIn": ok, "User": user}, "layout")
	})
	app.Get("/login", oidcClient.Login)
	app.Get("/callback", oidcClient.Callback)
	app.Get("/logout", oidcClient.Logout)

	partials := app.Group("/partials", auth.RequireLogin)
	partials.Get("/me", func(c fiber.Ctx) error {
		user, _ := auth.CurrentUser(c)
		return c.Render("partials/me", fiber.Map{"User": user})
	})
	partials.Get("/admin", auth.RequireRole("admin"), func(c fiber.Ctx) error {
		user, _ := auth.CurrentUser(c)
		return c.Render("partials/admin", fiber.Map{"User": user})
	})

	log.Fatal(app.Listen(cfg.ListenAddr))
}

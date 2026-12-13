package auth

import (
	"slices"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
)

type userLocalKey struct{}

func CurrentUser(c fiber.Ctx) (User, bool) {
	if u, ok := c.Locals(userLocalKey{}).(User); ok {
		return u, true
	}
	sess := session.FromContext(c)
	if sess == nil {
		return User{}, false
	}
	u, ok := sess.Get(keyUser).(User)
	return u, ok
}

// RequireLogin rejects requests without a session. Normal requests are
// redirected to /login; htmx requests get an HX-Redirect header instead,
// because htmx cannot follow a cross-origin redirect to Keycloak in an AJAX call.
func RequireLogin(c fiber.Ctx) error {
	u, ok := CurrentUser(c)
	if !ok {
		if c.Get("HX-Request") == "true" {
			c.Set("HX-Redirect", "/login")
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		return c.Redirect().To("/login")
	}
	c.Locals(userLocalKey{}, u)
	return c.Next()
}

func RequireRole(role string) fiber.Handler {
	return func(c fiber.Ctx) error {
		u, _ := CurrentUser(c)
		if !slices.Contains(u.Roles, role) {
			return c.Status(fiber.StatusForbidden).Render("partials/forbidden", fiber.Map{
				"User": u,
				"Role": role,
			})
		}
		return c.Next()
	}
}

package middlewares

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func RoleMiddleware(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			role, ok := c.Get("user_role").(string)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "user role not found",
				})
			}

			for _, allowedRole := range roles {
				if role == allowedRole {
					return next(c)
				}
			}

			return c.JSON(http.StatusForbidden, map[string]string{
				"error": "access denied",
			})
		}
	}
}

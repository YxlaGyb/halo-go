package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"openolah/internal/setup"
)

func SetupRedirectMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if setup.IsInitialized() {
			c.Next()
			return
		}

		path := c.Request.URL.Path

		if path == "/system/setup" || strings.HasPrefix(path, "/system/setup/") {
		c.Next()
		return
	}

		if strings.HasPrefix(path, "/styles/") ||
			strings.HasPrefix(path, "/js/") ||
			strings.HasPrefix(path, "/images/") ||
			strings.HasPrefix(path, "/ui-assets/") ||
			strings.HasPrefix(path, "/actuator/") ||
			strings.HasPrefix(path, "/apis/") ||
			strings.HasPrefix(path, "/api/") ||
			path == "/favicon.ico" {
			c.Next()
			return
		}

		c.Redirect(http.StatusFound, "/system/setup")
		c.Abort()
	}
}

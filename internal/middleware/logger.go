package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"openolah/pkg/config"
)

func Logger(logger *zap.Logger, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		status := c.Writer.Status()
		
		if cfg != nil && cfg.Debug.ErrorsOnly {
			if status >= 500 {
				cost := time.Since(start)
				logger.Error("Request Error",
					zap.Int("status", status),
					zap.String("method", c.Request.Method),
					zap.String("path", path),
					zap.String("query", query),
					zap.String("ip", c.ClientIP()),
					zap.Duration("cost", cost),
					zap.Any("errors", c.Errors),
				)
			}
		} else {
			cost := time.Since(start)
			logger.Info("Request Handled",
				zap.Int("status", status),
				zap.String("method", c.Request.Method),
				zap.String("path", path),
				zap.String("query", query),
				zap.String("ip", c.ClientIP()),
				zap.Duration("cost", cost),
			)
		}
	}
}

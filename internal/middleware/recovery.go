package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Recovery mimic @ControllerAdvice + @ExceptionHandler for unhandled exceptions
func Recovery(logger *zap.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if err, ok := recovered.(string); ok {
			logger.Error("Panic Recovered", zap.String("error", err))
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  http.StatusInternalServerError,
				"message": "Internal Server Error",
				"detail":  err,
			})
		}
		c.AbortWithStatus(http.StatusInternalServerError)
	})
}

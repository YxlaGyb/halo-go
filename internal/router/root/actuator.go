package root

import (
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"

	"openolah/internal/router"
)

var startTime = time.Now()

type ActuatorRouter struct{}

func NewActuatorRouter() *ActuatorRouter {
	return &ActuatorRouter{}
}

func (r *ActuatorRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	engine.GET("/actuator/info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"app": gin.H{
				"name":    "Openolah",
				"version": "1.0.0",
			},
			"java": gin.H{
				"version": runtime.Version(),
			},
			"os": gin.H{
				"name": runtime.GOOS,
				"arch": runtime.GOARCH,
			},
		})
	})

	engine.GET("/actuator/startup", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"startupDate": startTime.Format(time.RFC3339),
			"uptime":      time.Since(startTime).String(),
		})
	})
}

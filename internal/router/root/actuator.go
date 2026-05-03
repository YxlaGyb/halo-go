package root

import (
	"net/http"
	"os"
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
			"build": gin.H{
				"artifact": "openolah",
				"name":     "Openolah",
				"time":     startTime.Format(time.RFC3339),
				"version":  "1.0.0",
				"group":    "run.halo.app",
			},
			"git": gin.H{
				"branch": "main",
				"commit": gin.H{
					"id":   "unknown",
					"time": startTime.Format(time.RFC3339),
				},
			},
			"java": gin.H{
				"version": runtime.Version(),
				"vendor": gin.H{
					"name":    "Go",
					"version": runtime.Version(),
				},
				"runtime": gin.H{
					"name":    "Go Runtime",
					"version": runtime.Version(),
				},
				"jvm": gin.H{
					"name":    "Go",
					"vendor":  "Google",
					"version": runtime.Version(),
				},
			},
			"os": gin.H{
				"name":    runtime.GOOS,
				"version": runtime.GOOS,
				"arch":    runtime.GOARCH,
			},
			"database": gin.H{
				"name":    "SQLite",
				"version": "3.x",
			},
		})
	})

	engine.GET("/actuator/startup", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"springBootVersion": "2.0.0",
			"timeline": gin.H{
				"startTime": startTime.Format(time.RFC3339),
				"events":    []gin.H{},
			},
		})
	})

	engine.GET("/actuator/logfile", func(c *gin.Context) {
		c.String(http.StatusOK, "Log file not available in development mode.")
	})

	engine.POST("/actuator/restart", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Restarting...",
		})
		go func() {
			time.Sleep(100 * time.Millisecond)
			os.Exit(0)
		}()
	})
}

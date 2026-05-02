package setup

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	handlerSetup "openolah/internal/handler/setup"
	"openolah/internal/router"
	"openolah/internal/setup"
)

type SetupRouter struct {
	db *gorm.DB
}

func NewSetupRouter(db *gorm.DB) *SetupRouter {
	return &SetupRouter{db: db}
}

func (r *SetupRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	setupHTML := filepath.Join("./internal/templates", "setup.html")

	engine.GET("/system/setup", func(c *gin.Context) {
		if setup.IsInitialized() {
			c.Redirect(http.StatusFound, "/console/")
			return
		}
		if fileExists(setupHTML) {
			c.File(setupHTML)
			return
		}
		c.String(http.StatusNotFound, "Setup page not found")
	})

	engine.POST("/system/setup", handlerSetup.SetupHandler(r.db))
	engine.POST("/system/setup/database/test", handlerSetup.TestDatabaseConnection)
	engine.POST("/system/setup/multi-step", handlerSetup.MultiStepSetupHandler())

	engine.GET("/apis/api.console.halo.run/v1alpha1/system/is-setup", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"isInitialized": setup.IsInitialized(),
		})
	})

	api := engine.Group("/api/v1")
	{
		api.GET("/system/setup", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"isInitialized": setup.IsInitialized(),
			})
		})

		api.POST("/system/setup", handlerSetup.ExtendedSetupHandler())

		api.POST("/system/setup/database/test", handlerSetup.TestDatabaseConnection)
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

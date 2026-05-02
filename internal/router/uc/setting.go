package uc

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type SettingRouter struct{}

func NewSettingRouter() *SettingRouter {
	return &SettingRouter{}
}

func (r *SettingRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	apiV1 := engine.Group("/api/v1alpha1")
	apiV1.Use(middleware.AuthMiddleware())
	{
		apiV1.GET("/settings/:name", console.GetSetting)
		apiV1.PUT("/settings/:name", console.SaveSetting)
	}
}

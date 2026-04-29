package uc

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type UserPreferenceRouter struct{}

func NewUserPreferenceRouter() *UserPreferenceRouter {
	return &UserPreferenceRouter{}
}

func (r *UserPreferenceRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	uc := engine.Group(router.GroupVersionUC.Path())
	uc.Use(middleware.AuthMiddleware())
	{
		uc.GET("/user-preferences/:group", handlers.GetUserPreference())
		uc.PUT("/user-preferences/:group", handlers.UpdateUserPreference())
		uc.GET("/annotationsettings", handlers.ListAnnotationSettings)
	}
}

package uc

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handlers"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type NotificationRouter struct{}

func NewNotificationRouter() *NotificationRouter {
	return &NotificationRouter{}
}

func (r *NotificationRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	notification := engine.Group(router.GroupVersionNotification.Path())
	notification.Use(middleware.AuthMiddleware())
	{
		notification.GET("/userspaces/:username/notifications", handlers.ListUserNotifications)
		notification.PUT("/userspaces/:username/notifications/:name", handlers.MarkNotificationAsRead)
	}
}

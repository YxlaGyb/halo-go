package uc

import (
	"github.com/gin-gonic/gin"

	"openolah/internal/handler/console"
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
		notification.GET("/userspaces/:username/notifications", console.ListUserNotifications)
		notification.PUT("/userspaces/:username/notifications/:name", console.MarkNotificationAsRead)
		notification.GET("/userspaces/:username/notification-preferences", console.ListNotificationPreferences)
		notification.POST("/userspaces/:username/notification-preferences", console.SaveNotificationPreferences)
	}
}

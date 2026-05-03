package uc

import (
	"github.com/gin-gonic/gin"

	handlerConsole "openolah/internal/handler/console"
	"openolah/internal/middleware"
	"openolah/internal/router"
)

type SecurityRouter struct{}

func NewSecurityRouter() *SecurityRouter {
	return &SecurityRouter{}
}

func (r *SecurityRouter) Register(engine *gin.Engine, deps *router.Dependencies) {
	ucSecurity := engine.Group("/apis/uc.api.security.halo.run/v1alpha1")
	ucSecurity.Use(middleware.AuthMiddleware())
	{
		ucSecurity.GET("/personalaccesstokens", handlerConsole.ListPATs)
		ucSecurity.POST("/personalaccesstokens", handlerConsole.CreatePAT)
		ucSecurity.GET("/personalaccesstokens/:name", handlerConsole.GetPAT)
		ucSecurity.PUT("/personalaccesstokens/:name/actions/revocation", handlerConsole.RevokePAT)
		ucSecurity.PUT("/personalaccesstokens/:name/actions/restoration", handlerConsole.RestorePAT)
		ucSecurity.DELETE("/personalaccesstokens/:name", handlerConsole.DeletePAT)

		ucSecurity.GET("/devices", handlerConsole.ListDevices)
		ucSecurity.DELETE("/devices/:deviceId", handlerConsole.RevokeDevice)

		ucSecurity.GET("/authentications/two-factor/settings", handlerConsole.GetTwoFactorSettings)
		ucSecurity.PUT("/authentications/two-factor/settings", handlerConsole.UpdateTwoFactorSettings)
	}
}

package console

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetTwoFactorSettings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "uc.api.security.halo.run/v1alpha1",
		"kind":       "TwoFactorSetting",
		"metadata": gin.H{
			"name": "two-factor-settings",
		},
		"spec": gin.H{
			"enabled": false,
		},
	})
}

func UpdateTwoFactorSettings(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SystemConfigByGroup(c *gin.Context) {
	group := c.Param("group")
	cm, err := getConfigMap(c.Request.Context(), group)
	if err != nil {
		c.JSON(http.StatusOK, map[string]interface{}{})
		return
	}
	c.JSON(http.StatusOK, convertConfigMapToHaloFormat(*cm))
}

func UpdateSystemConfigByGroup(c *gin.Context) {
	group := c.Param("group")

	var req struct {
		Data map[string]string `json:"data"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cm, err := getConfigMap(c.Request.Context(), group)
	if err != nil {
		cm, err = createConfigMap(c.Request.Context(), group, req.Data)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, convertConfigMapToHaloFormat(*cm))
		return
	}

	cm.Data = req.Data
	if err := updateExtension(c.Request.Context(), cm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, convertConfigMapToHaloFormat(*cm))
}

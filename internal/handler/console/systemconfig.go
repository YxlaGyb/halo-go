package console

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/settings"
	"openolah/internal/handler/shared"
)

const systemConfigMapName = "system"

func SystemConfigByGroup(c *gin.Context) {
	group := c.Param("group")

	cm := settings.NewConfigMap(systemConfigMapName)
	if err := shared.GetExtension(c.Request.Context(), systemConfigMapName, cm); err != nil {
		c.JSON(http.StatusOK, map[string]interface{}{})
		return
	}

	if cm.Data == nil {
		c.JSON(http.StatusOK, map[string]interface{}{})
		return
	}

	jsonStr, ok := cm.Data[group]
	if !ok || jsonStr == "" {
		c.JSON(http.StatusOK, map[string]interface{}{})
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		c.JSON(http.StatusOK, map[string]interface{}{})
		return
	}

	c.JSON(http.StatusOK, result)
}

func UpdateSystemConfigByGroup(c *gin.Context) {
	group := c.Param("group")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	jsonBytes, err := json.Marshal(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	cm := settings.NewConfigMap(systemConfigMapName)
	err = shared.GetExtension(c.Request.Context(), systemConfigMapName, cm)
	if err != nil {
		cm.Data = map[string]string{
			group: string(jsonBytes),
		}
		if err := shared.CreateExtension(c.Request.Context(), cm); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusNoContent)
		return
	}

	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}
	cm.Data[group] = string(jsonBytes)

	if err := shared.UpdateExtension(c.Request.Context(), cm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

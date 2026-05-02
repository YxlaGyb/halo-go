package console

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/settings"
	"openolah/internal/handler/shared"
)

const userPreferencePrefix = "user-preferences-"

func GetUserPreference() gin.HandlerFunc {
	return func(c *gin.Context) {
		group := c.Param("group")
		username, exists := c.Get("username")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Anonymous user is not allowed to access user preference"})
			return
		}

		cm, err := shared.GetConfigMap(c.Request.Context(), userPreferencePrefix+username.(string))
		if err != nil {
			c.JSON(http.StatusOK, nil)
			return
		}

		if cm.Data == nil {
			c.JSON(http.StatusOK, nil)
			return
		}

		data, ok := cm.Data[group]
		if !ok {
			c.JSON(http.StatusOK, nil)
			return
		}

		var result interface{}
		if err := json.Unmarshal([]byte(data), &result); err != nil {
			c.JSON(http.StatusOK, nil)
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

func UpdateUserPreference() gin.HandlerFunc {
	return func(c *gin.Context) {
		group := c.Param("group")
		username, exists := c.Get("username")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Anonymous user is not allowed to access user preference"})
			return
		}

		var body interface{}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Request body is required"})
			return
		}

		jsonData, err := json.Marshal(body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		name := userPreferencePrefix + username.(string)
		cm, err := shared.GetConfigMap(c.Request.Context(), name)
		if err != nil {
			cm = settings.NewConfigMap(name)
			cm.Data = make(map[string]string)
		}

		if cm.Data == nil {
			cm.Data = make(map[string]string)
		}

		cm.Data[group] = string(jsonData)

		if err := shared.UpdateExtension(c.Request.Context(), cm); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.Status(http.StatusNoContent)
	}
}

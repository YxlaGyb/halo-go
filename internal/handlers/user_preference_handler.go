package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openolah/internal/models"
)

const userPreferencePrefix = "user-preferences-"

func GetUserPreference(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		group := c.Param("group")
		username, exists := c.Get("username")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Anonymous user is not allowed to access user preference"})
			return
		}

		var configMap models.ConfigMap
		err := db.Where("name = ?", userPreferencePrefix+username.(string)).First(&configMap).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusOK, nil)
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if configMap.Data == nil {
			c.JSON(http.StatusOK, nil)
			return
		}

		data, ok := configMap.Data[group]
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

func UpdateUserPreference(db *gorm.DB) gin.HandlerFunc {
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

		var configMap models.ConfigMap
		err = db.Where("name = ?", userPreferencePrefix+username.(string)).First(&configMap).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				configMap = models.ConfigMap{
					Name: userPreferencePrefix + username.(string),
					Data: make(map[string]string),
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}

		if configMap.Data == nil {
			configMap.Data = make(map[string]string)
		}

		configMap.Data[group] = string(jsonData)

		if configMap.ID == 0 {
			err = db.Create(&configMap).Error
		} else {
			err = db.Save(&configMap).Error
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.Status(http.StatusNoContent)
	}
}

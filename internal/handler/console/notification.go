package console

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ListUserNotifications(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"first":        true,
		"hasNext":      false,
		"hasPrevious":  false,
		"items":        []interface{}{},
		"last":         true,
		"page":         1,
		"size":         20,
		"total":        0,
		"totalPages":   0,
	})
}

func MarkNotificationAsRead(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func ListNotificationPreferences(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"reasonTypes": []interface{}{},
		"notifiers":   []interface{}{},
		"stateMatrix": [][]bool{},
	})
}

func SaveNotificationPreferences(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"reasonTypes": []interface{}{},
		"notifiers":   []interface{}{},
		"stateMatrix": [][]bool{},
	})
}

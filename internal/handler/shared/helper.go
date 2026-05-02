package shared

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func ParseIntQuery(c *gin.Context, key string, defaultValue int) int {
	if val := c.Query(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil && i > 0 {
			return i
		}
	}
	return defaultValue
}

func ParseLabelSelector(selector string) map[string]string {
	if selector == "" {
		return nil
	}
	labels := make(map[string]string)
	return labels
}

func ContentWrapper(snapshotName, raw, content, rawType string) map[string]interface{} {
	return map[string]interface{}{
		"snapshotName": snapshotName,
		"raw":          raw,
		"content":      content,
		"rawType":      rawType,
	}
}

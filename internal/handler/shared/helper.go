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
	
	pairs := splitString(selector, ',')
	for _, pair := range pairs {
		if pair == "" {
			continue
		}
		kv := splitString(pair, '=')
		if len(kv) == 2 {
			labels[kv[0]] = kv[1]
		}
	}
	
	return labels
}

func splitString(s string, sep rune) []string {
	var result []string
	var current string
	for _, r := range s {
		if r == sep {
			result = append(result, current)
			current = ""
		} else {
			current += string(r)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func ContentWrapper(snapshotName, raw, content, rawType string) map[string]interface{} {
	return map[string]interface{}{
		"snapshotName": snapshotName,
		"raw":          raw,
		"content":      content,
		"rawType":      rawType,
	}
}

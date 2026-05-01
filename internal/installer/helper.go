package installer

import "strings"

func getString(spec map[string]interface{}, key string) string {
	if val, ok := spec[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getInt(spec map[string]interface{}, key string) int {
	if val, ok := spec[key]; ok {
		switch v := val.(type) {
		case int:
			return v
		case float64:
			return int(v)
		}
	}
	return 0
}

func getBool(spec map[string]interface{}, key string) bool {
	if val, ok := spec[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

func getStringSlice(spec map[string]interface{}, key string) []string {
	if val, ok := spec[key]; ok {
		if slice, ok := val.([]interface{}); ok {
			result := []string{}
			for _, item := range slice {
				if str, ok := item.(string); ok {
					result = append(result, str)
				}
			}
			return result
		}
	}
	return []string{}
}

func replaceVariables(content, username, timestamp string) string {
	result := content
	result = strings.ReplaceAll(result, "${username}", username)
	result = strings.ReplaceAll(result, "${timestamp}", timestamp)
	return result
}

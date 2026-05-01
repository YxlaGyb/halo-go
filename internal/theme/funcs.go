package theme

import (
	"fmt"
	"html/template"
	"reflect"
	"strings"
	"time"
)

func (te *TemplateEngine) urlFunc(path string) string {
	if len(path) > 0 && path[0] == '/' {
		return path
	}
	return "/" + path
}

func (te *TemplateEngine) assetFunc(path string) string {
	return "/assets/" + path
}

func (te *TemplateEngine) cssFunc(path string) string {
	return "/assets/css/" + path
}

func (te *TemplateEngine) jsFunc(path string) string {
	return "/assets/js/" + path
}

func (te *TemplateEngine) imgFunc(path string) string {
	return "/assets/img/" + path
}

func (te *TemplateEngine) dateFunc(t time.Time, format string) string {
	if format == "" {
		format = "2006-01-02 15:04:05"
	}
	return t.Format(format)
}

func (te *TemplateEngine) truncateFunc(s string, length int) string {
	runes := []rune(s)
	if len(runes) <= length {
		return s
	}
	return string(runes[:length]) + "..."
}

func (te *TemplateEngine) htmlFunc(s string) template.HTML {
	return template.HTML(s)
}

func (te *TemplateEngine) sliceFunc(s string, start, end int) string {
	runes := []rune(s)
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start >= end {
		return ""
	}
	return string(runes[start:end])
}

func (te *TemplateEngine) lowerFunc(s string) string {
	return strings.ToLower(s)
}

func (te *TemplateEngine) upperFunc(s string) string {
	return strings.ToUpper(s)
}

func (te *TemplateEngine) titleFunc(s string) string {
	return strings.Title(s)
}

func (te *TemplateEngine) mulFunc(a, b int) int {
	return a * b
}

func (te *TemplateEngine) addFunc(a, b int) int {
	return a + b
}

func (te *TemplateEngine) subFunc(a, b int) int {
	return a - b
}

func (te *TemplateEngine) divFunc(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

func (te *TemplateEngine) iterateFunc(n int) []int {
	result := make([]int, n)
	for i := 0; i < n; i++ {
		result[i] = i
	}
	return result
}

func (te *TemplateEngine) lenFunc(v interface{}) int {
	if v == nil {
		return 0
	}

	switch val := v.(type) {
	case string:
		return len([]rune(val))
	case []interface{}:
		return len(val)
	default:
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
			return rv.Len()
		}
		return 0
	}
}

func (te *TemplateEngine) dictFunc(values ...interface{}) (map[string]interface{}, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("dict requires an even number of arguments")
	}
	result := make(map[string]interface{})
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict keys must be strings")
		}
		result[key] = values[i+1]
	}
	return result, nil
}

func (te *TemplateEngine) containsFunc(s, substr string) bool {
	return strings.Contains(s, substr)
}

func (te *TemplateEngine) hasPrefixFunc(s, prefix string) bool {
	return strings.HasPrefix(s, prefix)
}

func (te *TemplateEngine) hasSuffixFunc(s, suffix string) bool {
	return strings.HasSuffix(s, suffix)
}

func (te *TemplateEngine) joinFunc(sep string, items []string) string {
	return strings.Join(items, sep)
}

func (te *TemplateEngine) defaultFunc(defaultValue interface{}, v interface{}) interface{} {
	if v == nil {
		return defaultValue
	}
	switch val := v.(type) {
	case string:
		if val == "" {
			return defaultValue
		}
	case int:
		if val == 0 {
			return defaultValue
		}
	case bool:
		return val
	}
	return v
}

func (te *TemplateEngine) seqFunc(start, end int) []int {
	if start > end {
		return []int{}
	}
	result := make([]int, end-start+1)
	for i := start; i <= end; i++ {
		result[i-start] = i
	}
	return result
}

func (te *TemplateEngine) initGlobalFuncs() {
	te.globalFuncs = template.FuncMap{
		"url":       te.urlFunc,
		"asset":     te.assetFunc,
		"css":       te.cssFunc,
		"js":        te.jsFunc,
		"img":       te.imgFunc,
		"date":      te.dateFunc,
		"truncate":  te.truncateFunc,
		"html":      te.htmlFunc,
		"safeHTML":  te.htmlFunc,
		"slice":     te.sliceFunc,
		"lower":     te.lowerFunc,
		"upper":     te.upperFunc,
		"title":     te.titleFunc,
		"mul":       te.mulFunc,
		"add":       te.addFunc,
		"sub":       te.subFunc,
		"div":       te.divFunc,
		"iterate":   te.iterateFunc,
		"len":       te.lenFunc,
		"dict":      te.dictFunc,
		"contains":  te.containsFunc,
		"hasPrefix": te.hasPrefixFunc,
		"hasSuffix": te.hasSuffixFunc,
		"join":      te.joinFunc,
		"default":   te.defaultFunc,
		"seq":       te.seqFunc,
	}
}

package theme

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"
)

type TemplateFunc map[string]interface{}

type TemplateCache struct {
	templates map[string]*template.Template
	mu        sync.RWMutex
	theme     *Theme
	funcMap   template.FuncMap
}

func NewTemplateCache(theme *Theme) *TemplateCache {
	return &TemplateCache{
		templates: make(map[string]*template.Template),
		theme:     theme,
		funcMap:   make(template.FuncMap),
	}
}

func (tc *TemplateCache) RegisterFunc(name string, fn interface{}) {
	tc.funcMap[name] = fn
}

func (tc *TemplateCache) GetFuncMap() template.FuncMap {
	return tc.funcMap
}

func (tc *TemplateCache) Get(name string) (*template.Template, bool) {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	tpl, ok := tc.templates[name]
	return tpl, ok
}

func (tc *TemplateCache) Set(name string, tpl *template.Template) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.templates[name] = tpl
}

func (tc *TemplateCache) Has(name string) bool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	_, ok := tc.templates[name]
	return ok
}

func (tc *TemplateCache) Delete(name string) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	delete(tc.templates, name)
}

func (tc *TemplateCache) Clear() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.templates = make(map[string]*template.Template)
}

func (tc *TemplateCache) GetTheme() *Theme {
	return tc.theme
}

type TemplateEngine struct {
	themeManager *ThemeManager
	caches       map[string]*TemplateCache
	mu           sync.RWMutex
	globalFuncs  template.FuncMap
}

func NewTemplateEngine(themeManager *ThemeManager) *TemplateEngine {
	te := &TemplateEngine{
		themeManager: themeManager,
		caches:       make(map[string]*TemplateCache),
		globalFuncs:  make(template.FuncMap),
	}
	te.initGlobalFuncs()
	return te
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

// dict creates a dictionary from key-value pairs
// Usage: {{ dict "key1" "value1" "key2" "value2" }}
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

// default returns the first non-empty value
// Usage: {{ default "fallback" .Value }}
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

// seq generates a sequence of integers from start to end (inclusive)
// Usage: {{ seq 1 5 }} -> [1, 2, 3, 4, 5]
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

func (te *TemplateEngine) GetCache(themeName string) (*TemplateCache, bool) {
	te.mu.RLock()
	defer te.mu.RUnlock()
	cache, ok := te.caches[themeName]
	return cache, ok
}

func (te *TemplateEngine) GetOrCreateCache(themeName string, theme *Theme) *TemplateCache {
	te.mu.Lock()
	defer te.mu.Unlock()

	if cache, ok := te.caches[themeName]; ok {
		return cache
	}

	cache := NewTemplateCache(theme)
	for name, fn := range te.globalFuncs {
		cache.RegisterFunc(name, fn)
	}
	te.caches[themeName] = cache
	return cache
}

func (te *TemplateEngine) DeleteCache(themeName string) {
	te.mu.Lock()
	defer te.mu.Unlock()
	delete(te.caches, themeName)
}

func (te *TemplateEngine) ClearAllCaches() {
	te.mu.Lock()
	defer te.mu.Unlock()
	for name := range te.caches {
		delete(te.caches, name)
	}
}

func (te *TemplateEngine) CompileTemplate(themeName string, templatePath string) (*template.Template, error) {
	fmt.Printf("[DEBUG] CompileTemplate called for theme=%s, template=%s\n", themeName, templatePath)

	cache, ok := te.GetCache(themeName)
	if !ok {
		fmt.Printf("[DEBUG] Cache not found for %s, creating new cache\n", themeName)
		theme, exists := te.themeManager.Get(themeName)
		if !exists {
			return nil, fmt.Errorf("theme %s not found", themeName)
		}
		cache = te.GetOrCreateCache(themeName, theme)
	} else {
		fmt.Printf("[DEBUG] Found existing cache for %s\n", themeName)
	}

	// Get template name from path (e.g., "index.html" -> "index")
	templateName := strings.TrimSuffix(templatePath, ".html")

	// Check if we have a cached template for this specific template
	cacheKey := "page:" + templateName
	if cached, ok := cache.Get(cacheKey); ok {
		fmt.Printf("[DEBUG] Found cached compiled template for %s/%s\n", themeName, templateName)
		return cached, nil
	}
	fmt.Printf("[DEBUG] No cached template for %s/%s, compiling...\n", themeName, templateName)

	theme, exists := te.themeManager.Get(themeName)
	if !exists {
		return nil, fmt.Errorf("theme %s not found", themeName)
	}

	templateDir := theme.GetTemplatePath()

	// Create a root template
	tpl := template.New("root").Funcs(cache.GetFuncMap())

	// First, recursively parse all module templates (in modules/ subdirectory)
	// This must be done before parsing the page template so that page template
	// can override blocks defined in module templates
	modulesDir := filepath.Join(templateDir, "modules")
	if _, err := os.Stat(modulesDir); err == nil {
		if err := filepath.Walk(modulesDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(info.Name(), ".html") {
				return nil
			}

			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("failed to read module template file %s: %w", path, err)
			}

			// Calculate template name: relative path from templateDir without extension
			relPath, err := filepath.Rel(templateDir, path)
			if err != nil {
				return fmt.Errorf("failed to get relative path for %s: %w", path, err)
			}

			// Use forward slashes for template names (consistent with template references)
			moduleTemplateName := strings.TrimSuffix(relPath, ".html")
			moduleTemplateName = strings.ReplaceAll(moduleTemplateName, string(filepath.Separator), "/")

			_, err = tpl.New(moduleTemplateName).Parse(string(data))
			if err != nil {
				return fmt.Errorf("failed to parse module template %s: %w", moduleTemplateName, err)
			}

			return nil
		}); err != nil {
			return nil, fmt.Errorf("failed to walk modules directory: %w", err)
		}
	}

	// Then, parse the requested page template (after modules so it can override blocks)
	pageTemplatePath := filepath.Join(templateDir, templatePath)
	pageData, err := os.ReadFile(pageTemplatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read page template %s: %w", templatePath, err)
	}

	_, err = tpl.New(templateName).Parse(string(pageData))
	if err != nil {
		return nil, fmt.Errorf("failed to parse page template %s: %w", templateName, err)
	}

	// Store with a cache key specific to this page template
	cache.Set(cacheKey, tpl)

	return tpl, nil
}

func (te *TemplateEngine) CompileTemplateFromString(themeName string, name string, content string) (*template.Template, error) {
	cache, ok := te.GetCache(themeName)
	if !ok {
		return nil, fmt.Errorf("template cache not found for theme %s", themeName)
	}

	tpl, err := template.New(name).Funcs(cache.GetFuncMap()).Parse(content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template from string: %w", err)
	}

	return tpl, nil
}

func (te *TemplateEngine) Render(themeName string, templatePath string, data interface{}) (string, error) {
	tpl, err := te.CompileTemplate(themeName, templatePath)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	// Get template name from path (e.g., "index.html" -> "index")
	templateName := strings.TrimSuffix(templatePath, ".html")
	if err := tpl.ExecuteTemplate(&buf, templateName, data); err != nil {
		return "", fmt.Errorf("failed to render template %s: %w", templateName, err)
	}

	return buf.String(), nil
}

func (te *TemplateEngine) RenderToWriter(themeName string, templatePath string, data interface{}, w io.Writer) error {
	tpl, err := te.CompileTemplate(themeName, templatePath)
	if err != nil {
		return err
	}

	// Get template name from path (e.g., "index.html" -> "index")
	templateName := strings.TrimSuffix(templatePath, ".html")
	if err := tpl.ExecuteTemplate(w, templateName, data); err != nil {
		return fmt.Errorf("failed to render template %s: %w", templateName, err)
	}

	return nil
}

func (te *TemplateEngine) ListTemplates(themeName string) ([]string, error) {
	theme, exists := te.themeManager.Get(themeName)
	if !exists {
		return nil, fmt.Errorf("theme %s not found", themeName)
	}

	templateDir := theme.GetTemplatePath()
	if _, err := os.Stat(templateDir); os.IsNotExist(err) {
		return []string{}, nil
	}

	var templates []string
	err := filepath.Walk(templateDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Ext(path) == ".html" {
			relPath, err := filepath.Rel(templateDir, path)
			if err != nil {
				return err
			}
			templates = append(templates, relPath)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	return templates, nil
}

func (te *TemplateEngine) ReloadTemplate(themeName string, templatePath string) error {
	te.mu.RLock()
	cache, ok := te.caches[themeName]
	te.mu.RUnlock()

	if !ok {
		return fmt.Errorf("template cache not found for theme %s", themeName)
	}

	cache.Delete(templatePath)

	_, err := te.CompileTemplate(themeName, templatePath)
	return err
}

func (te *TemplateEngine) ReloadTheme(themeName string) error {
	te.mu.Lock()
	defer te.mu.Unlock()

	fmt.Printf("[DEBUG] ReloadTheme called for %s\n", themeName)

	if cache, ok := te.caches[themeName]; ok {
		fmt.Printf("[DEBUG] Clearing existing cache for %s\n", themeName)
		cache.Clear()
	}

	theme, exists := te.themeManager.Get(themeName)
	if !exists {
		return fmt.Errorf("theme %s not found", themeName)
	}

	cache := NewTemplateCache(theme)
	for name, fn := range te.globalFuncs {
		cache.RegisterFunc(name, fn)
	}
	te.caches[themeName] = cache
	fmt.Printf("[DEBUG] Created new cache for %s\n", themeName)

	return nil
}

var globalTemplateEngine *TemplateEngine

func InitTemplateEngine(themeManager *ThemeManager) *TemplateEngine {
	if globalTemplateEngine == nil {
		globalTemplateEngine = NewTemplateEngine(themeManager)
	}
	return globalTemplateEngine
}

func GetTemplateEngine() *TemplateEngine {
	return globalTemplateEngine
}

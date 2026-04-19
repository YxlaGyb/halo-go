package theme

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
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
		"url":      te.urlFunc,
		"asset":    te.assetFunc,
		"css":      te.cssFunc,
		"js":       te.jsFunc,
		"img":      te.imgFunc,
		"date":     te.dateFunc,
		"truncate": te.truncateFunc,
		"html":     te.htmlFunc,
		"safeHTML": te.htmlFunc,
		"slice":    te.sliceFunc,
		"lower":    te.lowerFunc,
		"upper":    te.upperFunc,
		"title":    te.titleFunc,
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
	cache, ok := te.GetCache(themeName)
	if !ok {
		theme, exists := te.themeManager.Get(themeName)
		if !exists {
			return nil, fmt.Errorf("theme %s not found", themeName)
		}
		cache = te.GetOrCreateCache(themeName, theme)
	}

	if cached, ok := cache.Get(templatePath); ok {
		return cached, nil
	}

	theme, exists := te.themeManager.Get(themeName)
	if !exists {
		return nil, fmt.Errorf("theme %s not found", themeName)
	}

	fullPath := filepath.Join(theme.GetTemplatePath(), templatePath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file %s: %w", templatePath, err)
	}

	tpl, err := template.New(templatePath).Funcs(cache.GetFuncMap()).Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template %s: %w", templatePath, err)
	}

	cache.Set(templatePath, tpl)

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
	if err := tpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to render template: %w", err)
	}

	return buf.String(), nil
}

func (te *TemplateEngine) RenderToWriter(themeName string, templatePath string, data interface{}, w io.Writer) error {
	tpl, err := te.CompileTemplate(themeName, templatePath)
	if err != nil {
		return err
	}

	if err := tpl.Execute(w, data); err != nil {
		return fmt.Errorf("failed to render template: %w", err)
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

	if cache, ok := te.caches[themeName]; ok {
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

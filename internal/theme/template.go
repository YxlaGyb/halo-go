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
)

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

	templateName := strings.TrimSuffix(templatePath, ".html")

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

	tpl := template.New("root").Funcs(cache.GetFuncMap())

	if err := te.parseModules(tpl, templateDir); err != nil {
		return nil, fmt.Errorf("failed to walk modules directory: %w", err)
	}

	pageTemplatePath := filepath.Join(templateDir, templatePath)
	pageData, err := os.ReadFile(pageTemplatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read page template %s: %w", templatePath, err)
	}

	_, err = tpl.New(templateName).Parse(string(pageData))
	if err != nil {
		return nil, fmt.Errorf("failed to parse page template %s: %w", templateName, err)
	}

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

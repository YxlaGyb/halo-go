package theme

import (
	"html/template"
	"sync"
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

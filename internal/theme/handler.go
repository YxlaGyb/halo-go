package theme

import (
	"net/http"
	"strings"
)

type ResourceHandler struct {
	resourceCache *ResourceCache
	themeManager  *ThemeManager
}

func NewResourceHandler(themeManager *ThemeManager, resourceCache *ResourceCache) *ResourceHandler {
	return &ResourceHandler{
		resourceCache: resourceCache,
		themeManager:  themeManager,
	}
}

func (rh *ResourceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	theme := rh.themeManager.GetActiveTheme()
	if theme == nil {
		http.NotFound(w, r)
		return
	}

	path := r.URL.Path
	path = strings.TrimPrefix(path, "/assets/")
	path = strings.TrimPrefix(path, "/static/")

	if err := rh.resourceCache.ServeResource(w, r, theme.GetName(), path); err != nil {
		http.NotFound(w, r)
	}
}

type ThemeResourceHandler struct {
	resourceCache *ResourceCache
	themeManager  *ThemeManager
}

func NewThemeResourceHandler(themeManager *ThemeManager, resourceCache *ResourceCache) *ThemeResourceHandler {
	return &ThemeResourceHandler{
		resourceCache: resourceCache,
		themeManager:  themeManager,
	}
}

func (trh *ThemeResourceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	parts := strings.SplitN(strings.TrimPrefix(path, "/themes/"), "/", 2)
	if len(parts) < 2 {
		http.NotFound(w, r)
		return
	}

	themeName := parts[0]
	resourcePath := parts[1]

	resourcePath = strings.TrimPrefix(resourcePath, "assets/")

	if err := trh.resourceCache.ServeResource(w, r, themeName, resourcePath); err != nil {
		http.NotFound(w, r)
	}
}

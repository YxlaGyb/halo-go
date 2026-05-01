package theme

import (
	"bytes"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type ResourceType string

const (
	ResourceTypeCSS   ResourceType = "css"
	ResourceTypeJS    ResourceType = "js"
	ResourceTypeImage ResourceType = "image"
	ResourceTypeFont  ResourceType = "font"
	ResourceTypeOther ResourceType = "other"
)

type CachedResource struct {
	Content      []byte
	ContentType  string
	LastModified time.Time
	ETag         string
	Size         int64
	ThemeName    string
	Path         string
}

type ResourceCache struct {
	cache    map[string]*CachedResource
	mu       sync.RWMutex
	maxSize  int64
	maxAge   time.Duration
	themeDir string
}

func NewResourceCache(themeDir string, maxSize int64, maxAge time.Duration) *ResourceCache {
	return &ResourceCache{
		cache:    make(map[string]*CachedResource),
		maxSize:  maxSize,
		maxAge:   maxAge,
		themeDir: themeDir,
	}
}

func (rc *ResourceCache) Get(key string) (*CachedResource, bool) {
	rc.mu.RLock()
	resource, ok := rc.cache[key]
	rc.mu.RUnlock()

	if ok && time.Since(resource.LastModified) > rc.maxAge {
		rc.mu.Lock()
		delete(rc.cache, key)
		rc.mu.Unlock()
		return nil, false
	}
	return resource, ok
}

func (rc *ResourceCache) Set(key string, resource *CachedResource) {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	if rc.maxSize > 0 {
		var totalSize int64
		for _, r := range rc.cache {
			totalSize += r.Size
		}
		if totalSize+resource.Size > rc.maxSize {
			rc.evictOldest()
		}
	}

	rc.cache[key] = resource
}

func (rc *ResourceCache) Delete(key string) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	delete(rc.cache, key)
}

func (rc *ResourceCache) Clear() {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.cache = make(map[string]*CachedResource)
}

func (rc *ResourceCache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time
	for key, resource := range rc.cache {
		if oldestTime.IsZero() || resource.LastModified.Before(oldestTime) {
			oldestKey = key
			oldestTime = resource.LastModified
		}
	}
	if oldestKey != "" {
		delete(rc.cache, oldestKey)
	}
}

func (rc *ResourceCache) GetThemeStaticPath(themeName string) string {
	// Try templates/assets first (for fuwari theme)
	templatesAssetsPath := filepath.Join(rc.themeDir, themeName, "templates", "assets")
	if _, err := os.Stat(templatesAssetsPath); err == nil {
		return templatesAssetsPath
	}
	// Fallback to assets directory
	return filepath.Join(rc.themeDir, themeName, "assets")
}

func (rc *ResourceCache) GetResource(themeName string, resourcePath string) (*CachedResource, error) {
	key := fmt.Sprintf("%s:%s", themeName, resourcePath)

	if cached, ok := rc.Get(key); ok {
		return cached, nil
	}

	staticPath := rc.GetThemeStaticPath(themeName)
	fullPath := filepath.Join(staticPath, resourcePath)

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read resource file: %w", err)
	}

	info, err := os.Stat(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat resource file: %w", err)
	}

	contentType := rc.determineContentType(resourcePath)

	etag := fmt.Sprintf(`"%x"`, Hash(data))

	resource := &CachedResource{
		Content:      data,
		ContentType:  contentType,
		LastModified: info.ModTime(),
		ETag:         etag,
		Size:         info.Size(),
		ThemeName:    themeName,
		Path:         resourcePath,
	}

	rc.Set(key, resource)

	return resource, nil
}

func (rc *ResourceCache) determineContentType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))

	contentTypeMap := map[string]string{
		".css":   "text/css; charset=utf-8",
		".js":    "application/javascript; charset=utf-8",
		".json":  "application/json",
		".xml":   "application/xml",
		".html":  "text/html; charset=utf-8",
		".txt":   "text/plain; charset=utf-8",
		".png":   "image/png",
		".jpg":   "image/jpeg",
		".jpeg":  "image/jpeg",
		".gif":   "image/gif",
		".svg":   "image/svg+xml",
		".ico":   "image/x-icon",
		".webp":  "image/webp",
		".woff":  "font/woff",
		".woff2": "font/woff2",
		".ttf":   "font/ttf",
		".eot":   "application/vnd.ms-fontobject",
		".otf":   "font/otf",
	}

	if ct, ok := contentTypeMap[ext]; ok {
		return ct
	}

	return mime.TypeByExtension(ext)
}

func (rc *ResourceCache) ServeResource(w http.ResponseWriter, r *http.Request, themeName string, resourcePath string) error {
	resource, err := rc.GetResource(themeName, resourcePath)
	if err != nil {
		return err
	}

	ifNoneMatch := r.Header.Get("If-None-Match")
	if ifNoneMatch == resource.ETag {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}

	w.Header().Set("Content-Type", resource.ContentType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", resource.Size))
	w.Header().Set("ETag", resource.ETag)
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", int(rc.maxAge.Seconds())))

	http.ServeContent(w, r, resourcePath, resource.LastModified, bytes.NewReader(resource.Content))

	return nil
}

func Hash(data []byte) uint64 {
	var hash uint64 = 5381
	for _, c := range data {
		hash = ((hash << 5) + hash) + uint64(c)
	}
	return hash
}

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

// ThemeResourceHandler serves theme-specific resources by theme name from URL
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

	// Extract theme name and resource path
	// URL format: /themes/{name}/assets/{path}
	parts := strings.SplitN(strings.TrimPrefix(path, "/themes/"), "/", 2)
	if len(parts) < 2 {
		http.NotFound(w, r)
		return
	}

	themeName := parts[0]
	resourcePath := parts[1]

	// Remove "assets/" prefix if present
	resourcePath = strings.TrimPrefix(resourcePath, "assets/")

	if err := trh.resourceCache.ServeResource(w, r, themeName, resourcePath); err != nil {
		http.NotFound(w, r)
	}
}

func (rc *ResourceCache) PreloadTheme(themeName string) error {
	staticPath := rc.GetThemeStaticPath(themeName)
	if _, err := os.Stat(staticPath); os.IsNotExist(err) {
		return nil
	}

	return filepath.Walk(staticPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(staticPath, path)
		if err != nil {
			return err
		}

		_, err = rc.GetResource(themeName, relPath)
		if err != nil {
			fmt.Printf("Failed to preload resource %s: %v\n", relPath, err)
		}

		return nil
	})
}

var globalResourceCache *ResourceCache

func InitResourceCache(themeDir string, maxSize int64, maxAge time.Duration) *ResourceCache {
	if globalResourceCache == nil {
		globalResourceCache = NewResourceCache(themeDir, maxSize, maxAge)
	}
	return globalResourceCache
}

func GetResourceCache() *ResourceCache {
	return globalResourceCache
}

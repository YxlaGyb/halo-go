package manager

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type Route struct {
	Path       string
	Methods    []string
	Handler    gin.HandlerFunc
	PluginName string
}

type Router struct {
	routes map[string]*Route
	mu     sync.RWMutex
	engine *gin.Engine
	group  *gin.RouterGroup
}

func NewRouter(engine *gin.Engine) *Router {
	group := engine.Group("/api/plugins")
	return &Router{
		routes: make(map[string]*Route),
		engine: engine,
		group:  group,
	}
}

func (r *Router) Register(pluginName string, path string, methods []string, handler gin.HandlerFunc) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	fullPath := fmt.Sprintf("/api/plugins/%s%s", pluginName, path)

	if _, exists := r.routes[fullPath]; exists {
		return fmt.Errorf("route %s already registered", fullPath)
	}

	route := &Route{
		Path:       fullPath,
		Methods:    methods,
		Handler:    handler,
		PluginName: pluginName,
	}

	r.routes[fullPath] = route

	for _, method := range methods {
		switch method {
		case "GET":
			r.group.GET(path, handler)
		case "POST":
			r.group.POST(path, handler)
		case "PUT":
			r.group.PUT(path, handler)
		case "DELETE":
			r.group.DELETE(path, handler)
		case "PATCH":
			r.group.PATCH(path, handler)
		}
	}

	return nil
}

func (r *Router) Unregister(pluginName string, path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	fullPath := fmt.Sprintf("/api/plugins/%s%s", pluginName, path)

	route, exists := r.routes[fullPath]
	if !exists {
		return fmt.Errorf("route %s not found", fullPath)
	}

	if route.PluginName != pluginName {
		return fmt.Errorf("route %s does not belong to plugin %s", fullPath, pluginName)
	}

	delete(r.routes, fullPath)

	return nil
}

func (r *Router) UnregisterAll(pluginName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	toDelete := make([]string, 0)
	for path, route := range r.routes {
		if route.PluginName == pluginName {
			toDelete = append(toDelete, path)
		}
	}

	for _, path := range toDelete {
		delete(r.routes, path)
	}

	return nil
}

func (r *Router) GetRoutes(pluginName string) []*Route {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var routes []*Route
	for _, route := range r.routes {
		if route.PluginName == pluginName {
			routes = append(routes, route)
		}
	}

	return routes
}

func (r *Router) GetAllRoutes() []*Route {
	r.mu.RLock()
	defer r.mu.RUnlock()

	routes := make([]*Route, 0, len(r.routes))
	for _, route := range r.routes {
		routes = append(routes, route)
	}

	return routes
}

func (r *Router) Exists(pluginName string, path string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	fullPath := fmt.Sprintf("/api/plugins/%s%s", pluginName, path)
	_, exists := r.routes[fullPath]
	return exists
}

func (r *Router) GetRoute(pluginName string, path string) (*Route, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	fullPath := fmt.Sprintf("/api/plugins/%s%s", pluginName, path)
	route, exists := r.routes[fullPath]
	return route, exists
}

type DynamicRouter struct {
	router       *Router
	pluginRoutes map[string][]*Route
	mu           sync.RWMutex
}

func NewDynamicRouter(engine *gin.Engine) *DynamicRouter {
	return &DynamicRouter{
		router:       NewRouter(engine),
		pluginRoutes: make(map[string][]*Route),
	}
}

func (dr *DynamicRouter) RegisterPluginRoutes(pluginName string, routes []Route) error {
	dr.mu.Lock()
	defer dr.mu.Unlock()

	for _, route := range routes {
		if err := dr.router.Register(pluginName, route.Path, route.Methods, route.Handler); err != nil {
			return err
		}

		fullPath := fmt.Sprintf("/api/plugins/%s%s", pluginName, route.Path)
		dr.pluginRoutes[pluginName] = append(dr.pluginRoutes[pluginName], &Route{
			Path:       fullPath,
			Methods:    route.Methods,
			Handler:    route.Handler,
			PluginName: pluginName,
		})
	}

	return nil
}

func (dr *DynamicRouter) UnregisterPluginRoutes(pluginName string) error {
	dr.mu.Lock()
	defer dr.mu.Unlock()

	routes := dr.pluginRoutes[pluginName]
	for _, route := range routes {
		dr.router.Unregister(pluginName, route.Path)
	}

	delete(dr.pluginRoutes, pluginName)

	return nil
}

func (dr *DynamicRouter) GetPluginRoutes(pluginName string) []*Route {
	dr.mu.RLock()
	defer dr.mu.RUnlock()
	return dr.pluginRoutes[pluginName]
}

func (dr *DynamicRouter) HandlePluginRequest(c *gin.Context) {
	pluginName := c.Param("plugin")
	path := c.Param("path")

	route, exists := dr.router.GetRoute(pluginName, "/"+path)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Plugin route not found",
		})
		return
	}

	route.Handler(c)
}

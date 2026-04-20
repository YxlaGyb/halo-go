package router

import (
	"github.com/gin-gonic/gin"
)

type Registry struct {
	engine *gin.Engine
	deps   *Dependencies
}

func NewRegistry(engine *gin.Engine, deps *Dependencies) *Registry {
	return &Registry{
		engine: engine,
		deps:   deps,
	}
}

func (r *Registry) Register(routers ...Router) {
	for _, router := range routers {
		router.Register(r.engine, r.deps)
	}
}

func (r *Registry) Dependencies() *Dependencies {
	return r.deps
}

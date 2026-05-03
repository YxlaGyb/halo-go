package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"openolah/internal/di"
	"openolah/internal/handler/console"
	"openolah/internal/middleware"
	appserver "openolah/internal/server"
	"go.uber.org/zap"
)

// @SpringBootApplication
func main() {
	app, err := di.InitializeApp()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	if app.Config.Server.Mode != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.CORS())
	r.Use(middleware.Logger(app.Logger, app.Config))
	r.Use(middleware.Recovery(app.Logger))

	// 设置全局DB变量供handler使用
	console.SetDB(app.DB)

	if err := appserver.Bootstrap(r, app.DB, app.SearchEngine); err != nil {
		log.Fatalf("Failed to bootstrap runtime services: %v", err)
	}

	// Register Routes
	api := r.Group("/api/v1")
	{
		api.POST("/posts", app.PostController.CreatePost)
		api.GET("/posts", app.PostController.ListPosts)
		api.GET("/posts/:id", app.PostController.GetPost)
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", app.Config.Server.Port),
		Handler: r,
	}

	go func() {
		app.Logger.Info(fmt.Sprintf("Halo Go Server started on port %d", app.Config.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			app.Logger.Fatal("Listen error", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	app.Logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		app.Logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	app.Logger.Info("Server exiting")
}

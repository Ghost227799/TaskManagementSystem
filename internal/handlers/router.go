package handlers

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"task-management-service/internal/middleware"
	"task-management-service/pkg/database"

	"github.com/gin-gonic/gin"
)

// SetupRouter configures and returns the Gin router
func SetupRouter(
	taskHandler *TaskHandler,
	authHandler *AuthHandler,
	userHandler *UserHandler,
	authMiddleware *middleware.AuthMiddleware,
) *gin.Engine {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Create router
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"time":   time.Now().UTC(),
		})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Auth routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Task routes (protected)
		tasks := v1.Group("/tasks")
		tasks.Use(authMiddleware.Authenticate())
		{
			tasks.POST("", taskHandler.CreateTask)
			tasks.GET("", taskHandler.ListTasks)
			tasks.GET("/:id", taskHandler.GetTask)
			tasks.PUT("/:id", taskHandler.UpdateTask)
			tasks.DELETE("/:id", taskHandler.DeleteTask)
		}

		// User routes (protected)
		users := v1.Group("/users")
		users.Use(authMiddleware.Authenticate())
		{
			users.GET("/profile", userHandler.GetProfile)
			users.GET("/:id", userHandler.GetUser)
		}
	}

	// Graceful shutdown handler
	router.GET("/shutdown", func(c *gin.Context) {
		log.Println("Received shutdown signal")
		os.Exit(0)
	})

	return router
}

// StartServer starts the HTTP server with graceful shutdown
func StartServer(router *gin.Engine, port string) {
	// Start server in a goroutine
	go func() {
		if err := router.Run(":" + port); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}

// HealthCheck returns a health check handler
func HealthCheck(db *database.PostgreSQL) gin.HandlerFunc {
	return func(c *gin.Context) {
		health := db.Health()
		status := http.StatusOK
		if health["status"] != "healthy" {
			status = http.StatusServiceUnavailable
		}

		c.JSON(status, health)
	}
}

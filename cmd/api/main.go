package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"task-management-service/internal/config"
	"task-management-service/internal/handlers"
	"task-management-service/internal/middleware"
	"task-management-service/internal/repository"
	"task-management-service/internal/service"
	"task-management-service/pkg/database"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := database.NewPostgreSQL(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	taskRepo := repository.NewTaskRepository(db.DB)
	userRepo := repository.NewUserRepository(db.DB)

	// Initialize services
	taskService := service.NewTaskService(taskRepo, cfg.Worker.AutoCompleteDelay)
	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userService, cfg.JWT.Secret, cfg.JWT.Expiry)

	// Initialize handlers
	taskHandler := handlers.NewTaskHandler(taskService)
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Setup router
	router := handlers.SetupRouter(taskHandler, authHandler, userHandler, authMiddleware)

	// Graceful shutdown
	go func() {
		if err := router.Run(":" + cfg.Server.Port); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}

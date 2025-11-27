package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/adityavhlvy/go-fiber-clean-template/internal/config"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/config/database"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/delivery/http/controller"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/delivery/http/middleware"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/delivery/http/route"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/repository"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/usecase"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/utils"
	"github.com/gofiber/fiber/v3"
)

func main() {
	// 1. Load Config
	cfg := config.LoadConfig()

	// 2. Init Logger
	utils.InitLogger(cfg.AppEnv, cfg.LogLevel, "go-fiber-clean-service", cfg.LogPath)
	logger := utils.GetLogger()

	// 3. Connect Database
	db, err := database.ConnectDB()
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// 3.1 Run Migrations
	if err := database.RunMigrations(db); err != nil {
		logger.Fatal().Err(err).Msg("Failed to run database migrations")
	}

	// 4. Setup Dependency Injection
	userRepo := repository.NewUserRepository(db)
	userUC := usecase.NewUserUsecase(userRepo)
	userController := controller.NewUserController(userUC)

	// 5. Setup Fiber App
	app := fiber.New(fiber.Config{
		AppName: "Go Fiber Clean Template",
	})

	// 6. Setup Middleware
	app.Use(middleware.RequestLogger())

	// 7. Setup Routes
	route.SetupRoutes(app, userController)

	// 8. Start Server (Graceful Shutdown)
	addr := fmt.Sprintf(":%s", cfg.AppPort)

	// Create channel for idle connections
	idleConnsClosed := make(chan struct{})

	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		logger.Info().Msg("Shutting down server...")

		if err := app.Shutdown(); err != nil {
			logger.Error().Err(err).Msg("Server shutdown error")
		}
		close(idleConnsClosed)
	}()

	logger.Info().Msgf("Server starting on %s", addr)
	if err := app.Listen(addr); err != nil {
		logger.Error().Err(err).Msg("Server listen error")
	}

	<-idleConnsClosed
	logger.Info().Msg("Server shutdown complete")
}

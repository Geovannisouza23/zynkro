package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"zynkro-backend/internal/application/usecases"
	"zynkro-backend/internal/infrastructure/database"
	"zynkro-backend/internal/infrastructure/email"
	infraRepo "zynkro-backend/internal/infrastructure/repositories"
	"zynkro-backend/internal/infrastructure/security"
	"zynkro-backend/internal/interfaces/http/handlers"
	"zynkro-backend/internal/interfaces/http/middleware"
	"zynkro-backend/pkg/config"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, database.PostgresConfig{
		Host:     cfg.DatabaseHost,
		Port:     cfg.DatabasePort,
		User:     cfg.DatabaseUser,
		Password: cfg.DatabasePass,
		Name:     cfg.DatabaseName,
		SSLMode:  cfg.DatabaseSSL,
	})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	userRepo := infraRepo.NewUserRepositoryPG(pool)
	leadRepo := infraRepo.NewLeadRepositoryPG(pool)

	hasher := security.NewBcryptHasher()
	tokenManager := security.NewJWTTokenManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTTTL())
	emailSender := email.NewEmailSender()

	sendEmailUC := usecases.NewSendEmailUseCase(emailSender)
	captureLeadUC := usecases.NewCaptureLeadUseCase(leadRepo)
	registerUC := usecases.NewRegisterUserUseCase(userRepo, hasher, tokenManager, captureLeadUC, sendEmailUC)
	loginUC := usecases.NewLoginUserUseCase(userRepo, hasher, tokenManager)

	authHandler := handlers.NewAuthHandler(registerUC, loginUC)
	leadHandler := handlers.NewLeadHandler(captureLeadUC)
	dashboardHandler := handlers.NewDashboardHandler()

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger())
	router.Use(corsMiddleware(cfg.FrontendURL))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		api.POST("/leads", leadHandler.Capture)

		protected := api.Group("/")
		protected.Use(middleware.RequireAuth(tokenManager))
		{
			protected.GET("/dashboard/insights", dashboardHandler.Insights)
		}
	}

	log.Printf("Zynkro backend running on :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func corsMiddleware(frontendURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", frontendURL)
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

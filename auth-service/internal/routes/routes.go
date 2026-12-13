package routes

import (
	"auth_service/internal/config"
	"auth_service/internal/handlers"
	"auth_service/internal/middleware"
	"auth_service/internal/repositories"
	"auth_service/internal/services"
	"auth_service/internal/validators"
	"database/sql"
	"log"

	//"strconv"

	"github.com/gin-gonic/gin"
)

func PrintRoutes(r *gin.Engine) {
	log.Println("========== REGISTERED ROUTES ==========")

	for _, route := range r.Routes() {
		log.Printf("%-7s %-40s %s",
			route.Method,
			route.Path,
			route.Handler,
		)
	}

	log.Println("=======================================")
}

func SetUpRouter(db *sql.DB, config *config.Settings) *gin.Engine {
	r := gin.Default()

	// load keys
	pvtKey, err := validators.LoadPrivateKey(config.JWTAccessPrivateKeyPath)
	if err != nil {
		log.Fatalf("Failed to load private key: %v", err)
	}
	if pvtKey == nil {
		log.Fatal("Loaded private key is nil")
	}
	publicKey, err := validators.LoadPublicKey(config.JWTAccessPublicKeyPath)
	if err != nil {
		log.Fatalf("Failed to load public key: %v", err)
	}
	if pvtKey == nil {
		log.Fatal("Loaded public key is nil")
	}

	authMiddleware := middleware.NewAuthMiddleware(publicKey, config.JWTIssuer)

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)
	emailVerificationRepo := repositories.NewVerificationRepository(db)

	//
	emailService := services.NewEmailService(
		config.SMTPFromEmail,
		config.SMTPPassword,
		config.SMTPHost, // e.g. "smtp.gmail.com"
		"587",
	)

	// Initialize handlers here
	authHandler := handlers.NewAuthHandler(
		userRepo,
		sessionRepo,
		emailVerificationRepo,
		emailService,
		pvtKey,
		config.JWTIssuer,
		config.JWTAccessTokenExpiry,
		config.JWTRefreshTokenExpiry,
	)
	userHandler := handlers.NewUserHandler(
		userRepo,
	)
	healthHandler := handlers.NewHealthHandler(
		db,
	)

	// =====================================
	// Public Routes (No authentication)
	// =====================================
	publicRoutes := r.Group("/api/v1")
	{
		// Authentication
		publicRoutes.POST("/auth/login", authHandler.Login)
		publicRoutes.POST("/auth/register", authHandler.Register)

		// Email verification
		publicRoutes.POST("/auth/email/email-verify", authHandler.VerifyEmail)
		publicRoutes.POST("/auth/email/resend-verification", authHandler.ResendVerificationEmail)

		// Password management
		publicRoutes.POST("/auth/password/forgot", authHandler.ForgotPassword)
		publicRoutes.POST("/auth/password/reset", authHandler.ResetPassword)

		// Token refresh
		publicRoutes.POST("/auth/refresh", authHandler.RefreshToken)

		// Health check
		publicRoutes.GET("/health", healthHandler.Health)
	}

	// =====================================
	// Protected Routes (JWT required)
	// =====================================
	protectedRoutes := r.Group("/api/v1")
	protectedRoutes.Use(authMiddleware.Authenticate())
	{
		// Authentication
		protectedRoutes.POST("/auth/logout", authHandler.Logout)
		protectedRoutes.POST("/auth/logout-all", authHandler.LogoutAll)

		// Password management
		protectedRoutes.PUT("/auth/password/change", authHandler.ChangePassword)

		// User management
		protectedRoutes.GET("/users/me", userHandler.GetMe)
		protectedRoutes.PATCH("/users/me", userHandler.UpdateMe)
		protectedRoutes.DELETE("/users/me", userHandler.DeleteMe)

		// Session management
		protectedRoutes.GET("/sessions" /* sessionHandler.ListSessions */)
		protectedRoutes.DELETE("/sessions/:id" /* sessionHandler.RevokeSession */)

		// admin management
		protectedRoutes.PATCH("/validate-user", userHandler.ValidateUser)
		protectedRoutes.PATCH("approve-user", authHandler.ApproveUser)


	}

	// PrintRoutes(r)
	return r
}

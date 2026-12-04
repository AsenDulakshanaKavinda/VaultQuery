package main

import (
	"auth_service/internal/config"
	"auth_service/internal/infrastructure/store"
	"auth_service/internal/routes"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {

    // Production mode
    gin.SetMode(gin.ReleaseMode)


	// Load Config
	_, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	// Load env variables
	settings, err := config.LoadSettings()
	if err != nil {
		log.Fatal(err)
	}

    // Initialize database connection
    db, err := store.GetDB(settings.ConnStr)
	if err != nil {
	    log.Fatal(err)
	}

    // Initialize router
    router := routes.SetUpRouter(db)

    // Configure HTTP server
    server := &http.Server{
        Addr:         ":8070",
        Handler:      router,
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Start server in a goroutine
    go func() {
        log.Println("Server starting on :8070")

        if err := server.ListenAndServe(); err != nil &&
            !errors.Is(err, http.ErrServerClosed) {
            log.Fatalf("Server error: %v", err)
        }
    }()

    // Listen for termination signals
    quit := make(chan os.Signal, 1)

    signal.Notify(
        quit,
        syscall.SIGINT,
        syscall.SIGTERM,
    )

    // Block until termination signal
    sig := <-quit

    log.Printf("Received signal: %v", sig)
    log.Println("Shutting down server...")

    // Give active requests time to finish
    ctx, cancel := context.WithTimeout(
        context.Background(),
        30*time.Second,
    )
    defer cancel()

    // Graceful shutdown
    if err := server.Shutdown(ctx); err != nil {
        log.Printf("Graceful shutdown failed: %v", err)

        // Force shutdown if timeout exceeded
        if err := server.Close(); err != nil {
            log.Printf("Force shutdown failed: %v", err)
        }
    }

    // Close database connection
    if db != nil {
        if err := db.Close(); err != nil {
            log.Printf("Database close error: %v", err)
        }
    }

    log.Println("Server stopped successfully")
}
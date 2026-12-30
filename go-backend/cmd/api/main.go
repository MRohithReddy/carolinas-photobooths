package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MRohithReddy/carolinas-photobooths/internal/middleware"
	"github.com/MRohithReddy/carolinas-photobooths/internal/photobooths"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required (e.g. postgres://photobooth:photobooth@localhost:5432/photobooths?sslmode=disable)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect to postgres: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping postgres: %v", err)
	}

	svc := photobooths.NewService(pool)
	if err := svc.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure schema: %v", err)
	}

	handler := photobooths.NewHandler(svc)

	allowedOrigins := middleware.ParseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS"))
	if len(allowedOrigins) == 0 {
		log.Println("warning: ALLOWED_ORIGINS is not set; cross-origin requests will be rejected")
	}

	r := gin.Default()
	r.Use(middleware.CORS(allowedOrigins))

	r.GET("/health", func(c *gin.Context) {
		pingCtx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()
		if err := pool.Ping(pingCtx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	contactRateLimiter := middleware.NewRateLimiter(5, time.Minute)
	adminRateLimiter := middleware.NewRateLimiter(60, time.Minute)

	api := r.Group("/api")
	{
		contact := api.Group("/contact")
		contact.Use(contactRateLimiter.Middleware())
		{
			contact.GET("", handler.GetContacts)
			contact.POST("", handler.CreateContact)
			contact.PUT("/:id", handler.UpdateContact)
			contact.DELETE("/:id", handler.DeleteContact)
		}

		// Admin endpoints are grouped separately so OAuth 2.0 auth middleware
		// can be attached here in the next step without affecting public forms.
		admin := api.Group("/admin")
		admin.Use(adminRateLimiter.Middleware())
		{
			admin.GET("/contacts", handler.GetAdminContacts)
			admin.PATCH("/contacts/:id", handler.PatchAdminContactStatus)
			admin.DELETE("/contacts/:id", handler.DeleteContact)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

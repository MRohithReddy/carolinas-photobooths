package main

import (
	"context"
	"log"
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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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

	r.GET("/api/contact", handler.GetContacts)
	r.POST("/api/contact", handler.CreateContact)
	r.PUT("/api/contact/:id", handler.UpdateContact)
	r.DELETE("/api/contact/:id", handler.DeleteContact)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

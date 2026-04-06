package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/campus-connect/go-service/handlers"
	"github.com/campus-connect/go-service/middleware"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// CREATE NOTIFICATION TABLE IF NOT EXISTS
	// Since NestJS Prisma handles Event and User and relations, we'll let Go handle Notification table.
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS "Notification" (
			"id" SERIAL PRIMARY KEY,
			"event" VARCHAR(255) NOT NULL,
			"eventId" INTEGER NOT NULL,
			"title" VARCHAR(255) NOT NULL,
			"createdAt" TIMESTAMP NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Fatal("Failed to create Notification table:", err)
	}

	r := gin.Default()
	r.Use(middleware.GlobalErrorHandler())

	h := &handlers.Handler{DB: db}

	v1 := r.Group("/api/v1")
	{
		// Webhook endpoint (Requires Webhook signature)
		webhookGroup := v1.Group("/webhooks")
		webhookGroup.Use(middleware.WebhookSignatureMiddleware())
		{
			webhookGroup.POST("/events", h.HandleWebhook)
		}

		// API Key + Rate Limiting protected endpoints
		protected := v1.Group("/")
		protected.Use(middleware.ApiKeyMiddleware(), middleware.RateLimitingMiddleware())
		{
			protected.GET("/notifications", h.GetNotifications)
			
			analyticsGroup := protected.Group("/analytics")
			{
				analyticsGroup.GET("/popular", h.GetPopularAnalytics)
				analyticsGroup.GET("/categories", h.GetCategoryAnalytics)
				analyticsGroup.GET("/weekly", h.GetWeeklyAnalytics)
			}
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("Starting Go Service on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

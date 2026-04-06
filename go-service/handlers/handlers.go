package handlers

import (
	"database/sql"
	"net/http"

	"github.com/campus-connect/go-service/models"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	DB *sql.DB
}

func (h *Handler) HandleWebhook(c *gin.Context) {
	var payload models.WebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, models.RFC7807Error{
			Type:     "https://campusconnect.local/errors/bad-request",
			Title:    "Bad Request",
			Status:   http.StatusBadRequest,
			Detail:   err.Error(),
			Instance: c.Request.URL.Path,
		})
		return
	}

	// WaitGroup or Goroutine for bonus B
	go h.processWebhook(payload)

	c.JSON(http.StatusOK, gin.H{"status": "received"})
}

func (h *Handler) processWebhook(payload models.WebhookPayload) {
	_, err := h.DB.Exec(`
		INSERT INTO "Notification" ("event", "eventId", "title", "createdAt") 
		VALUES ($1, $2, $3, NOW())`,
		payload.Event, payload.Data.ID, payload.Data.Title)
	if err != nil {
		// Just log the error in a real app, since we are in a goroutine
	}
}

func (h *Handler) GetNotifications(c *gin.Context) {
	rows, err := h.DB.Query(`SELECT "id", "event", "eventId", "title", "createdAt" FROM "Notification" ORDER BY "createdAt" DESC LIMIT 50`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	notifications := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.Event, &n.EventID, &n.Title, &n.CreatedAt); err != nil {
			continue
		}
		notifications = append(notifications, n)
	}

	c.JSON(http.StatusOK, notifications)
}

func (h *Handler) GetPopularAnalytics(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT e."id", e."title", COUNT(p."A") as count 
		FROM "Event" e
		LEFT JOIN "_EventToUser" p ON e."id" = p."A" 
		GROUP BY e."id" 
		ORDER BY count DESC 
		LIMIT 5`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error: " + err.Error()})
		return
	}
	defer rows.Close()

	var stats []models.EventStats
	for rows.Next() {
		var s models.EventStats
		if err := rows.Scan(&s.EventID, &s.Title, &s.Count); err != nil {
			continue
		}
		stats = append(stats, s)
	}

	c.JSON(http.StatusOK, stats)
}

func (h *Handler) GetCategoryAnalytics(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT "category", COUNT(*) as count 
		FROM "Event" 
		GROUP BY "category"`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error: " + err.Error()})
		return
	}
	defer rows.Close()

	var stats []models.CategoryStats
	for rows.Next() {
		var s models.CategoryStats
		if err := rows.Scan(&s.Category, &s.Count); err != nil {
			continue
		}
		stats = append(stats, s)
	}

	c.JSON(http.StatusOK, stats)
}

func (h *Handler) GetWeeklyAnalytics(c *gin.Context) {
	// Simple weekly stats: number of events joined per day in the last 7 days.
	// Since Prisma M:N table "_EventToUser" doesn't have a timestamp,
	// we will proxy this by just grouping events created in the last 7 days by their 'date'.
	rows, err := h.DB.Query(`
		SELECT DATE("date") as day, COUNT(*) as count 
		FROM "Event" 
		WHERE "date" >= NOW() - INTERVAL '7 days'
		GROUP BY day 
		ORDER BY day ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error: " + err.Error()})
		return
	}
	defer rows.Close()

	type WeeklyStats struct {
		Day   string `json:"day"`
		Count int    `json:"count"`
	}

	var stats []WeeklyStats
	for rows.Next() {
		var s WeeklyStats
		if err := rows.Scan(&s.Day, &s.Count); err != nil {
			continue
		}
		stats = append(stats, s)
	}

	c.JSON(http.StatusOK, stats)
}

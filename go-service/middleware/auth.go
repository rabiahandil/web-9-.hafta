package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"bytes"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/campus-connect/go-service/models"
)

func ApiKeyMiddleware() gin.HandlerFunc {
	expectedAPIKey := os.Getenv("API_KEY")
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey != expectedAPIKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.RFC7807Error{
				Type:     "https://campusconnect.local/errors/unauthorized",
				Title:    "Unauthorized",
				Status:   http.StatusUnauthorized,
				Detail:   "Missing or invalid API Key",
				Instance: c.Request.URL.Path,
			})
			return
		}
		c.Next()
	}
}

func WebhookSignatureMiddleware() gin.HandlerFunc {
	webhookSecret := os.Getenv("WEBHOOK_SECRET")
	return func(c *gin.Context) {
		signatureHeader := c.GetHeader("X-Webhook-Signature")
		if signatureHeader == "" || len(signatureHeader) < 8 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.RFC7807Error{
				Type:     "https://campusconnect.local/errors/unauthorized",
				Title:    "Unauthorized",
				Status:   http.StatusUnauthorized,
				Detail:   "Missing webhook signature",
				Instance: c.Request.URL.Path,
			})
			return
		}

		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Cannot read body"})
			return
		}
		// restore body for next handler
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// Signature format: sha256=...
		providedMacHex := signatureHeader[7:]
		providedMac, err := hex.DecodeString(providedMacHex)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature format"})
			return
		}

		mac := hmac.New(sha256.New, []byte(webhookSecret))
		mac.Write(bodyBytes)
		expectedMac := mac.Sum(nil)

		if !hmac.Equal(providedMac, expectedMac) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.RFC7807Error{
				Type:     "https://campusconnect.local/errors/unauthorized",
				Title:    "Unauthorized",
				Status:   http.StatusUnauthorized,
				Detail:   "Invalid webhook signature",
				Instance: c.Request.URL.Path,
			})
			return
		}
		c.Next()
	}
}

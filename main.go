package main

import (
	"context"
	"crypto/rsa"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/go-github/v60/github"
	"golang.org/x/oauth2"

	"github.com/sre-compliance-checker/internal/config"
	"github.com/sre-compliance-checker/internal/handler"
	"github.com/sre-compliance-checker/internal/score"
	"github.com/sre-compliance-checker/internal/store"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Read private key for GitHub API authentication
	privateKeyPEM, err := config.ReadPrivateKey(cfg.GitHub.PrivateKeyPath)
	if err != nil {
		log.Fatalf("Failed to read private key: %v", err)
	}

	// Initialize GitHub client (using HTTP client for now, in production use JWT)
	// For production, parse privateKeyPEM as RSA key to create JWT tokens
	client := github.NewClient(&http.Client{
		Timeout: 10 * time.Second,
	})

	// Initialize in-memory store
	dataStore := store.NewStore()

	// Initialize SRE Scorer
	sreScorer := score.NewSREScorer(client, &cfg.Scoring)

	// Initialize handlers
	webhookHandler := handler.NewWebhookHandler(cfg.GitHub.WebhookSecret, dataStore, sreScorer)
	dashboardHandler := handler.NewDashboardHandler(dataStore, cfg)

	// Setup Gin router
	router := gin.Default()

	// Load HTML templates
	router.LoadHTMLGlob("templates/*.html")

	// Public routes
	router.GET("/health", healthCheck)
	router.GET("/login", loginPage)
	router.POST("/login", dashboardHandler.HandleLogin)

	// Webhook endpoint (public, signature-validated)
	router.POST("/webhook", webhookHandler.HandleWebhook)

	// Protected routes with authentication middleware
	protected := router.Group("")
	protected.Use(dashboardHandler.AuthMiddleware())
	{
		protected.GET("/dashboard", dashboardHandler.HandleDashboard)
		protected.POST("/api/delete-report", dashboardHandler.HandleDeleteReport)
		protected.GET("/logout", dashboardHandler.HandleLogout)
	}

	// Example: Initialize sample data for demo
	initializeSampleData(dataStore, &cfg)

	// Start server
	port := cfg.Server.Port
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, port)
	log.Printf("🚀 SRE Compliance Checker starting on %s", addr)
	log.Printf("📊 Dashboard: http://%s/login", addr)
	log.Printf("🪝 Webhook: http://%s/webhook", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// healthCheck endpoint for readiness probes
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"timestamp": time.Now().Unix(),
	})
}

// loginPage renders the login page
func loginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"error": "",
	})
}

// initializeSampleData adds sample compliance reports for demo purposes
func initializeSampleData(s *store.Store, cfg *config.Config) {
	sampleReports := []store.ComplianceReport{
		{
			RepoName: "acme-corp/api-service",
			PRNumber: 142,
			Author:   "alice",
			Score:    80,
			MaxScore: 100,
			Breakdown: map[string]bool{
				"Monitoring & Alerting":      true,
				"Documentation":              true,
				"Kubernetes Configuration":   false,
				"Health Checks":              true,
			},
			CheckDetails: map[string]int{
				"Monitoring & Alerting":      30,
				"Documentation":              10,
				"Kubernetes Configuration":   0,
				"Health Checks":              20,
			},
			Timestamp: time.Now().Add(-2 * time.Hour),
		},
		{
			RepoName: "acme-corp/web-frontend",
			PRNumber: 89,
			Author:   "bob",
			Score:    60,
			MaxScore: 100,
			Breakdown: map[string]bool{
				"Monitoring & Alerting":      false,
				"Documentation":              true,
				"Kubernetes Configuration":   false,
				"Health Checks":              true,
			},
			CheckDetails: map[string]int{
				"Monitoring & Alerting":      0,
				"Documentation":              10,
				"Kubernetes Configuration":   0,
				"Health Checks":              20,
			},
			Timestamp: time.Now().Add(-5 * time.Hour),
		},
		{
			RepoName: "acme-corp/data-pipeline",
			PRNumber: 156,
			Author:   "charlie",
			Score:    100,
			MaxScore: 100,
			Breakdown: map[string]bool{
				"Monitoring & Alerting":      true,
				"Documentation":              true,
				"Kubernetes Configuration":   true,
				"Health Checks":              true,
			},
			CheckDetails: map[string]int{
				"Monitoring & Alerting":      30,
				"Documentation":              10,
				"Kubernetes Configuration":   40,
				"Health Checks":              20,
			},
			Timestamp: time.Now().Add(-24 * time.Hour),
		},
	}

	for _, report := range sampleReports {
		s.Add(report)
	}

	log.Printf("✓ Initialized %d sample compliance reports", len(sampleReports))
}

// JWT Helper (for production use)
// This would be used to create JWT tokens for GitHub App authentication
func _createGitHubJWT(appID int, privateKey *rsa.PrivateKey) (string, error) {
	// In production, implement JWT creation with RS256 algorithm
	// Use github.com/golang-jwt/jwt for token generation
	return "", nil
}

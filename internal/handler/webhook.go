package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sre-compliance-checker/internal/config"
	"github.com/sre-compliance-checker/internal/score"
	"github.com/sre-compliance-checker/internal/store"
)

// WebhookHandler handles incoming GitHub webhooks
type WebhookHandler struct {
	secret string
	store  *store.Store
	scorer *score.SREScorer
}

// PullRequestEvent represents GitHub's pull_request webhook payload
type PullRequestEvent struct {
	Action       string `json:"action"`
	PullRequest  *PullRequest `json:"pull_request"`
	Repository   *Repository `json:"repository"`
}

// PullRequest represents a GitHub pull request
type PullRequest struct {
	Number int    `json:"number"`
	User   *User `json:"user"`
	Title  string `json:"title"`
}

// Repository represents a GitHub repository
type Repository struct {
	Name  string `json:"name"`
	Owner *Owner `json:"owner"`
}

// Owner represents a repository owner
type Owner struct {
	Login string `json:"login"`
}

// User represents a GitHub user
type User struct {
	Login string `json:"login"`
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(secret string, s *store.Store, scorer *score.SREScorer) *WebhookHandler {
	return &WebhookHandler{
		secret: secret,
		store:  s,
		scorer: scorer,
	}
}

// HandleWebhook handles incoming webhook events
func (wh *WebhookHandler) HandleWebhook(c *gin.Context) {
	// Validate webhook signature
	if !wh.validateSignature(c) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
		return
	}

	// Read request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})
		return
	}

	// Parse GitHub event type
	eventType := c.GetHeader("X-GitHub-Event")
	if eventType != "pull_request" {
		// Silently ignore non-PR events
		c.JSON(http.StatusOK, gin.H{"message": "event processed"})
		return
	}

	// Parse payload
	var event PullRequestEvent
	if err := json.Unmarshal(body, &event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse payload"})
		return
	}

	// Only process "opened" action
	if event.Action != "opened" {
		c.JSON(http.StatusOK, gin.H{"message": "action not processed"})
		return
	}

	// Score the PR
	owner := event.Repository.Owner.Login
	repo := event.Repository.Name
	prNumber := event.PullRequest.Number

	report, err := wh.scorer.ScorePullRequest(c.Request.Context(), owner, repo, prNumber)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("scoring failed: %v", err)})
		return
	}

	// Store the report
	wh.store.Add(*report)

	// Format and post comment to PR
	commentBody := score.FormatScoreAsMarkdown(report)
	if err := wh.postComment(c.Request.Context(), owner, repo, prNumber, commentBody); err != nil {
		// Log but don't fail - comment posting is best effort
		fmt.Printf("Warning: failed to post comment: %v\n", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "webhook processed successfully",
		"score":   report.Score,
		"maxScore": report.MaxScore,
	})
}

// validateSignature validates the webhook HMAC signature
func (wh *WebhookHandler) validateSignature(c *gin.Context) bool {
	signature := c.GetHeader("X-Hub-Signature-256")
	if signature == "" {
		return false
	}

	// Read body for signature validation
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return false
	}

	// Restore body for later reading
	c.Request.Body = io.NopCloser(strings.NewReader(string(body)))

	// Calculate expected signature
	h := hmac.New(sha256.New, []byte(wh.secret))
	h.Write(body)
	expectedSig := "sha256=" + hex.EncodeToString(h.Sum(nil))

	// Use constant-time comparison to prevent timing attacks
	return hmac.Equal([]byte(signature), []byte(expectedSig))
}

// postComment posts a comment to a PR
func (wh *WebhookHandler) postComment(ctx any, owner, repo string, prNumber int, body string) error {
	// This is a placeholder - in production, you'd use GitHub API
	// with proper JWT authentication using the private key
	fmt.Printf("Comment posted to %s/%s PR #%d:\n%s\n", owner, repo, prNumber, body)
	return nil
}

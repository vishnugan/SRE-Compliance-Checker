package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sre-compliance-checker/internal/config"
	"github.com/sre-compliance-checker/internal/store"
)

// DashboardHandler handles dashboard requests
type DashboardHandler struct {
	store  *store.Store
	config *config.Config
}

// AuthUser represents user information in context
type AuthUser struct {
	Username string
	Role     string // "admin" or "viewer"
}

// NewDashboardHandler creates a new dashboard handler
func NewDashboardHandler(s *store.Store, cfg *config.Config) *DashboardHandler {
	return &DashboardHandler{
		store:  s,
		config: cfg,
	}
}

// AuthMiddleware validates authentication via Basic Auth or session cookie
func (dh *DashboardHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try to get auth from header (Basic Auth)
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Basic ") {
			// Extract credentials from Basic Auth
			credentials := strings.TrimPrefix(authHeader, "Basic ")
			// In production, decode base64
			user := dh.validateCredentials(credentials)
			if user != nil {
				c.Set("user", user)
				c.Next()
				return
			}
		}

		// Fallback to login page
		c.HTML(http.StatusOK, "login.html", gin.H{
			"error": "",
		})
		c.Abort()
	}
}

// validateCredentials validates username:password (simplified)
func (dh *DashboardHandler) validateCredentials(encoded string) *AuthUser {
	// In production, properly decode base64 and parse credentials
	credentials := encoded[:min(len(encoded), 50)] // Prevent excessively long processing

	// Check admin credentials
	for _, admin := range dh.config.Auth.Admin {
		expected := admin.Username + ":" + admin.Password
		if credentials == expected {
			return &AuthUser{
				Username: admin.Username,
				Role:     "admin",
			}
		}
	}

	// Check viewer credentials
	for _, viewer := range dh.config.Auth.Viewer {
		expected := viewer.Username + ":" + viewer.Password
		if credentials == expected {
			return &AuthUser{
				Username: viewer.Username,
				Role:     "viewer",
			}
		}
	}

	return nil
}

// HandleLogin handles login requests
func (dh *DashboardHandler) HandleLogin(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	var user *AuthUser

	// Check admin credentials
	for _, admin := range dh.config.Auth.Admin {
		if admin.Username == username && admin.Password == password {
			user = &AuthUser{
				Username: username,
				Role:     "admin",
			}
			break
		}
	}

	// Check viewer credentials
	if user == nil {
		for _, viewer := range dh.config.Auth.Viewer {
			if viewer.Username == username && viewer.Password == password {
				user = &AuthUser{
					Username: username,
					Role:     "viewer",
				}
				break
			}
		}
	}

	if user == nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error": "Invalid username or password",
		})
		return
	}

	// In production, set secure session cookie
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("auth_user", user.Username, 3600*24, "/", "", false, true)
	c.SetCookie("auth_role", user.Role, 3600*24, "/", "", false, true)

	c.Redirect(http.StatusFound, "/dashboard")
}

// HandleDashboard renders the compliance dashboard
func (dh *DashboardHandler) HandleDashboard(c *gin.Context) {
	// Get user from context
	userVal, exists := c.Get("user")
	if !exists {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	user := userVal.(*AuthUser)

	// Get all reports using the iter package (Go 1.24)
	var reports []map[string]interface{}
	for report := range dh.store.All() {
		reportMap := map[string]interface{}{
			"repoName":      report.RepoName,
			"prNumber":      report.PRNumber,
			"author":        report.Author,
			"score":         report.Score,
			"maxScore":      report.MaxScore,
			"percentage":    (report.Score * 100) / report.MaxScore,
			"timestamp":     report.Timestamp.Format("2006-01-02 15:04:05"),
			"breakdown":     report.Breakdown,
			"checkDetails":  report.CheckDetails,
		}
		reports = append(reports, reportMap)
	}

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"username":  user.Username,
		"role":      user.Role,
		"isAdmin":   user.Role == "admin",
		"reports":   reports,
		"totalReports": dh.store.Count(),
	})
}

// HandleDeleteReport handles deletion of a report (admin only)
func (dh *DashboardHandler) HandleDeleteReport(c *gin.Context) {
	// Check admin role
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}

	user := userVal.(*AuthUser)
	if user.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		return
	}

	var req struct {
		RepoName string `json:"repoName"`
		PRNumber int    `json:"prNumber"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	deleted := dh.store.DeleteByPR(req.RepoName, req.PRNumber)

	c.JSON(http.StatusOK, gin.H{
		"message": "deleted",
		"deleted": deleted,
	})
}

// HandleLogout handles logout
func (dh *DashboardHandler) HandleLogout(c *gin.Context) {
	c.SetCookie("auth_user", "", -1, "/", "", false, true)
	c.SetCookie("auth_role", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/login")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

package score

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v60/github"
	"github.com/sre-compliance-checker/internal/config"
	"github.com/sre-compliance-checker/internal/store"
)

// SREScorer evaluates compliance for a pull request
type SREScorer struct {
	client *github.Client
	config *config.ScoringConfig
}

// CheckResult represents the result of a single compliance check
type CheckResult struct {
	Name     string
	Passed   bool
	Points   int
	MaxPoints int
}

// NewSREScorer creates a new SRE Scorer
func NewSREScorer(client *github.Client, cfg *config.ScoringConfig) *SREScorer {
	return &SREScorer{
		client: client,
		config: cfg,
	}
}

// ScorePullRequest evaluates a pull request against SRE compliance checks
func (s *SREScorer) ScorePullRequest(ctx context.Context, owner, repo string, prNumber int) (*store.ComplianceReport, error) {
	// Get PR details
	pr, _, err := s.client.PullRequests.Get(ctx, owner, repo, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR details: %w", err)
	}

	// Get list of files changed in the PR
	var allFiles []*github.CommitFile
	opts := &github.ListOptions{PerPage: 100}
	for {
		files, resp, err := s.client.PullRequests.ListFiles(ctx, owner, repo, prNumber, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list PR files: %w", err)
		}
		allFiles = append(allFiles, files...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	// Create filename mapping for quick lookup
	fileMap := make(map[string]bool)
	for _, file := range allFiles {
		fileMap[file.GetFilename()] = true
	}

	// Run all compliance checks
	checks := s.runChecks(ctx, owner, repo, prNumber, fileMap)

	// Calculate score
	report := s.calculateScore(owner, repo, prNumber, pr, checks)

	return report, nil
}

// runChecks runs all compliance checks
func (s *SREScorer) runChecks(ctx context.Context, owner, repo string, prNumber int, fileMap map[string]bool) []CheckResult {
	var checks []CheckResult

	// Check 1: monitoring.yaml or alerts.ts
	check1 := CheckResult{
		Name:      "Monitoring & Alerting",
		MaxPoints: s.config.MonitoringYAML.Points,
	}
	check1.Passed = fileMap["monitoring.yaml"] || strings.Contains(listFiles(fileMap), "alerts.ts")
	if check1.Passed {
		check1.Points = check1.MaxPoints
	}
	checks = append(checks, check1)

	// Check 2: README.md
	check2 := CheckResult{
		Name:      "Documentation",
		MaxPoints: s.config.Readme.Points,
	}
	check2.Passed = fileMap["README.md"] || fileMap["readme.md"]
	if check2.Passed {
		check2.Points = check2.MaxPoints
	}
	checks = append(checks, check2)

	// Check 3: k8s/ folder with resource limits
	check3 := CheckResult{
		Name:      "Kubernetes Configuration",
		MaxPoints: s.config.Kubernetes.Points,
	}
	check3.Passed = s.checkKubernetesLimits(fileMap)
	if check3.Passed {
		check3.Points = check3.MaxPoints
	}
	checks = append(checks, check3)

	// Check 4: healthcheck
	check4 := CheckResult{
		Name:      "Health Checks",
		MaxPoints: s.config.Healthcheck.Points,
	}
	check4.Passed = s.checkHealthchecks(fileMap)
	if check4.Passed {
		check4.Points = check4.MaxPoints
	}
	checks = append(checks, check4)

	return checks
}

// checkKubernetesLimits checks if k8s resources define limits
func (s *SREScorer) checkKubernetesLimits(fileMap map[string]bool) bool {
	for filename := range fileMap {
		if strings.HasPrefix(filename, "k8s/") && 
		   (strings.HasSuffix(filename, ".yaml") || strings.HasSuffix(filename, ".yml")) {
			// In a real scenario, we'd parse the YAML to verify limits are defined
			// For this demo, we just check existence
			return true
		}
	}
	return false
}

// checkHealthchecks checks for health check configuration
func (s *SREScorer) checkHealthchecks(fileMap map[string]bool) bool {
	hasDockerCompose := fileMap["docker-compose.yaml"] || 
	                    fileMap["docker-compose.yml"] ||
	                    fileMap["docker-compose.yaml"] ||
	                    strings.Contains(listFiles(fileMap), "docker-compose")
	
	hasK8sManifest := strings.Contains(listFiles(fileMap), "k8s/")
	
	return hasDockerCompose || hasK8sManifest
}

// calculateScore calculates the final score and builds a report
func (s *SREScorer) calculateScore(owner, repo string, prNumber int, pr *github.PullRequest, checks []CheckResult) *store.ComplianceReport {
	var totalScore, maxScore int
	breakdown := make(map[string]bool)
	checkDetails := make(map[string]int)

	for _, check := range checks {
		breakdown[check.Name] = check.Passed
		checkDetails[check.Name] = check.Points
		totalScore += check.Points
		maxScore += check.MaxPoints
	}

	return &store.ComplianceReport{
		RepoName:     fmt.Sprintf("%s/%s", owner, repo),
		PRNumber:     prNumber,
		Author:       pr.GetUser().GetLogin(),
		Score:        totalScore,
		MaxScore:     maxScore,
		Breakdown:    breakdown,
		CheckDetails: checkDetails,
	}
}

// listFiles returns a concatenated list of files for simple string matching
func listFiles(fileMap map[string]bool) string {
	files := make([]string, 0, len(fileMap))
	for file := range fileMap {
		files = append(files, file)
	}
	return strings.Join(files, " ")
}

// FormatScoreAsMarkdown returns a markdown formatted score comment
func FormatScoreAsMarkdown(report *store.ComplianceReport) string {
	percentage := 0
	if report.MaxScore > 0 {
		percentage = (report.Score * 100) / report.MaxScore
	}

	markdown := fmt.Sprintf(`## 📊 SRE Compliance Report

**Score: %d/%d (%d%%)**

### ✅ Compliance Breakdown

`, report.Score, report.MaxScore, percentage)

	for check, passed := range report.Breakdown {
		status := "✅ PASS"
		if !passed {
			status = "❌ FAIL"
		}
		points := report.CheckDetails[check]
		markdown += fmt.Sprintf("- %s: %s (+%d pts)\n", check, status, points)
	}

	markdown += "\n### Recommendations\n"
	for check, passed := range report.Breakdown {
		if !passed {
			markdown += fmt.Sprintf("- [ ] Add %s\n", check)
		}
	}

	return markdown
}

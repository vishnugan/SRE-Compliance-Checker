# Architecture & Integration Guide

## System Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     GitHub (External)                            │
│  • Webhook Events (pull_request events)                         │
│  • Pull Request Files/Metadata                                  │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         │ POST /webhook
                         │ HMAC-SHA256 Signature Validation
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│              Webhook Handler (webhook.go)                        │
│  • Validates HMAC signature                                     │
│  • Parses pull_request event                                    │
│  • Extracts repo/PR information                                 │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         │ Routes to SRE Scorer
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│           SRE Compliance Scorer (scorer.go)                      │
│  • Analyzes PR files                                            │
│  • Runs 4 compliance checks                                     │
│  • Calculates total score (0-100)                               │
│  • Formats markdown report                                      │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         │ Creates ComplianceReport
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│         In-Memory Store (store.go)                               │
│  • Thread-safe: sync.RWMutex                                   │
│  • Stores: []ComplianceReport                                   │
│  • Iter support: Go 1.24 iterator protocol                      │
└────────────────────────┬────────────────────────────────────────┘
                         │
        ┌────────────────┼────────────────┐
        │                │                │
        │ Displays       │ Queries        │ Exports
        │ in            │ for            │ (future)
        │ Dashboard     │ Analytics      │
        ▼                ▼                ▼
    [HTML UI]     [JSON API]        [Database]
```

## Data Flow

### 1. Webhook Ingestion Flow

```
GitHub Webhook
    ↓
validateSignature() ← webhook_secret from config.yaml
    ↓
Parse PullRequestEvent
    ↓
Extract: owner, repo, PR number
    ↓
SREScorer.ScorePullRequest()
    ↓
Run all checks against PR files
    ↓
Calculate Score
    ↓
Store.Add(ComplianceReport)
    ↓
Response: 200 OK + score summary
    ↓
(Optional) Post comment to PR
```

### 2. Dashboard Access Flow

```
User Request (GET /dashboard)
    ↓
AuthMiddleware()
    ↓
Check credentials (Basic Auth or Cookie)
    ↓
Validate role (admin or viewer)
    ↓
Store.All() → Iterator over reports
    ↓
Iterate with Go 1.24 iter pattern:
    for report := range store.All() {
        build template context
    }
    ↓
Render dashboard.html
    ↓
Display:
  • All compliance reports
  • Admin sees delete buttons
  • Viewer sees read-only
```

### 3. Authentication Flow

```
Login Form Submission (POST /login)
    ↓
Extract username/password
    ↓
Search admin credentials in config.yaml
    ↓
If found:
    Set role = "admin"
    ↓
Else search viewer credentials
    ↓
If found:
    Set role = "viewer"
    ↓
Else:
    Return 401 Unauthorized
    ↓
Set session cookies:
    • auth_user: username
    • auth_role: role/admin/viewer
    ↓
Redirect to /dashboard
```

## Package Structure

### internal/config

**Responsibility**: Load and parse YAML configuration

```
config.yaml (YAML file)
    ↓
LoadConfig(filepath)
    ↓
yaml.NewDecoder returns Config struct
    ↓
Contains: GitHubConfig, ServerConfig, AuthConfig, ScoringConfig
    ↓
ReadPrivateKey() for GitHub App key
```

**Key Functions**:
- `LoadConfig()` - Parse YAML into Config struct
- `ReadPrivateKey()` - Securely read PEM private key

### internal/store

**Responsibility**: Thread-safe in-memory data persistence

```
NewStore() → *Store
    ↓
Store struct:
    • mu sync.RWMutex
    • reports []ComplianceReport
    ↓
Operations:
    • Add(report) - write lock
    • GetAll() - read lock + copy
    • All() - Go 1.24 iterator
    • Delete(index) - write lock
    • DeleteByPR(repo, pr) - write lock
    • Count() - read lock
    • Clear() - write lock
```

**Thread Safety Pattern**:
```go
func (s *Store) Add(report ComplianceReport) {
    s.mu.Lock()           // Exclusive lock
    defer s.mu.Unlock()   // Unlock on return
    s.reports = append(s.reports, report)
}

func (s *Store) All() iter.Seq[ComplianceReport] {
    return func(yield func(ComplianceReport) bool) {
        s.mu.RLock()      // Shared read lock
        reports := make([]ComplianceReport, len(s.reports))
        copy(reports, s.reports)
        s.mu.RUnlock()    // Release lock immediately
        
        // Yield outside of lock to prevent deadlock
        for _, report := range reports {
            if !yield(report) { return }
        }
    }
}
```

### internal/score

**Responsibility**: SRE compliance evaluation

```
Input: PR owner, repo, number
    ↓
ScorePullRequest(ctx, owner, repo, prNumber)
    ↓
Fetch PR details via GitHub API
    ↓
List all files changed in PR
    ↓
runChecks() → []CheckResult
    ↓
    ├─ Check 1: monitoring.yaml or alerts.ts (+30)
    ├─ Check 2: README.md present (+10)
    ├─ Check 3: k8s/ with resource limits (+40)
    └─ Check 4: healthcheck in docker or k8s (+20)
    ↓
calculateScore()
    ↓
Return ComplianceReport with breakdown
    ↓
FormatScoreAsMarkdown() → string
```

**Scoring Algorithm**:
```
Each check has:
  • Name (string)
  • MaxPoints (int from config)
  • Passed (bool)
  • Points awarded (if passed = max, else 0)

Total Score = Sum of all points awarded
Max Score = Sum of all max points (always 100)
Percentage = (Score / MaxScore) * 100
```

### internal/handler

#### webhook.go

**Responsibility**: Process incoming GitHub webhooks

```
HandleWebhook(c *gin.Context)
    ↓
validateSignature()
    • Get X-Hub-Signature-256 header
    • Read request body
    • Calculate HMAC-SHA256
    • Constant-time comparison
    ↓
Parse X-GitHub-Event header
    • Only process "pull_request" events
    • Ignore others
    ↓
Unmarshal JSON → PullRequestEvent
    ↓
Check action == "opened"
    • Only process new PRs
    • Ignore edited, closed, etc.
    ↓
Call scorer.ScorePullRequest()
    ↓
Store.Add(report)
    ↓
postComment() - best effort
    ↓
Return 200 OK with score
```

#### dashboard.go

**Responsibility**: Dashboard UI and RBAC

```
Three main components:

1. AuthMiddleware()
   • Checks Basic Auth header
   • Validates username:password
   • Sets user in context
   • Falls back to login page

2. HandleDashboard(c *gin.Context)
   • Gets authenticated user
   • Uses Store.All() iterator
   • Builds template context
   • Renders dashboard.html

3. HandleDeleteReport(c *gin.Context)
   • Checks admin role
   • Validates request JSON
   • Calls Store.DeleteByPR()
   • Returns JSON response
```

## Concurrency Model

### Thread-Safe Scenarios

1. **Multiple goroutines reading** (Dashboard views)
   ```
   Goroutine 1: Read lock acquired
   Goroutine 2: Read lock acquired (concurrent)
   Goroutine 3: Read lock acquired (concurrent)
   All can read simultaneously
   ```

2. **Write then read** (Webhook then dashboard)
   ```
   Goroutine 1: Webhook handler
      Lock (write) → Add report → Unlock
   Goroutine 2: Dashboard
      Lock (read) → Get all reports → Unlock
   Operations are serialized at lock level
   ```

3. **Delete and iterate**
   ```
   Goroutine 1: Delete operation (write lock)
   Goroutine 2: Dashboard iteration
      Lock (read) at start → Copy all reports
      Release lock → Iterate copy
      Never holds lock during iteration
   ```

## Security Architecture

### 1. Webhook Signature Validation

```
Secret: webhookSecret from config.yaml

Process:
  payload = request body bytes
  signature_header = X-Hub-Signature-256
  
  calculated = "sha256=" + hex(HMAC-SHA256(payload, secret))
  
  expected = signature_header value
  
  Verified = ConstantTimeCompare(calculated, expected)
```

**Why HMAC SHA256?**
- Industry standard (GitHub uses it)
- Cryptographically secure
- Constant-time comparison prevents timing attacks

### 2. Authentication

```
Basic Auth:
  Header: Authorization: Basic base64(username:password)
  Decoded against config.yaml credentials
  
Session Cookies:
  auth_user - username (encrypted)
  auth_role - admin/viewer (encrypted)
  HttpOnly - not accessible to JavaScript
  SameSite - CSRF protection
```

### 3. Authorization (RBAC)

```
Viewer Role:
  ✅ GET /dashboard - view all reports
  ❌ POST /api/delete-report - forbidden
  ❌ Admin endpoints

Admin Role:
  ✅ GET /dashboard - view all reports
  ✅ POST /api/delete-report - can delete
  ✅ All admin features
```

## Configuration System

### config.yaml Structure

```yaml
github:
  app_id: unique identifier
  webhook_secret: HMAC secret key
  private_key_path: path to PEM file

server:
  port: listening port (default 8080)
  host: bind address (default localhost)

auth:
  admin:
    - username: string
      password: string
  viewer:
    - username: string
      password: string

scoring:
  monitoring_yaml:
    points: int
    description: string
  # ... more checks
```

### Loading Process

```
1. LoadConfig("config.yaml")
2. Check file exists and readable
3. yaml.NewDecoder reads file
4. Unmarshal into Config struct
5. Validate required fields
6. Return Config or error
```

## Go 1.24 Iterator Pattern

### Usage in Dashboard

```go
// Go 1.24 iterator method on Store
for report := range dh.store.All() {
    // report is ComplianceReport
    // Can process each report
    // Automatically handles cleanup
}
```

### Implementation in store.go

```go
func (s *Store) All() iter.Seq[ComplianceReport] {
    return func(yield func(ComplianceReport) bool) {
        // Acquire read lock
        s.mu.RLock()
        // Make copy while locked
        reports := make([]ComplianceReport, len(s.reports))
        copy(reports, s.reports)
        s.mu.RUnlock()
        
        // Iterate over copy (no lock held)
        for _, report := range reports {
            // Yield each report
            // If yield returns false, stop iteration
            if !yield(report) {
                return
            }
        }
    }
}
```

## Integration Checklist

- [x] config.yaml → config.Config loaded
- [x] config.Config → handler initialization
- [x] webhook validation → GitHub signature
- [x] score calculation → compliance rules
- [x] store management → thread-safe operations
- [x] dashboard rendering → iter template
- [x] authentication → Basic Auth + cookies
- [x] authorization → RBAC per endpoint
- [x] health endpoint → readiness check
- [x] error handling → proper HTTP codes

## Future Enhancement Points

### 1. Database Integration
Replace in-memory store with PostgreSQL:
- Persistent storage
- Advanced queries (filtering, sorting)
- Historical analysis
- Backup/restore capabilities

### 2. JWT Authentication
Replace Basic Auth:
- Token-based instead of credentials
- Refresh token support
- Better API security
- Stateless architecture

### 3. Webhook Retries
Add failure handling:
- Queue webhook processing
- Exponential backoff on failure
- Retry mechanism
- Webhook delivery guarantees

### 4. Advanced Scoring
Expand compliance checks:
- Custom check plugins
- Severity levels
- Historical trend analysis
- Predictive scoring

### 5. Monitoring
Add observability:
- Prometheus metrics
- ELK stack logging
- Grafana dashboards
- Alert thresholds

### 6. Distributed Architecture
Scale horizontally:
- Load balancing
- Cache layer (Redis)
- Message queue (RabbitMQ)
- Service mesh (Istio)

## Production Readiness

Current state: **MVP with solid foundation**

For production deployment:
1. ✅ Security hardened (HMAC, RBAC)
2. ✅ Error handling implemented
3. ✅ Thread-safe operations
4. ⚠️ Needs: Database persistence
5. ⚠️ Needs: JWT instead of Basic Auth
6. ⚠️ Needs: Comprehensive logging
7. ⚠️ Needs: Metrics/monitoring
8. ⚠️ Needs: Load testing

See DEPLOYMENT.md for production checklist.

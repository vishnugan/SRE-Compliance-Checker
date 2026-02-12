# SRE Compliance Checker - GitHub App

An automated SRE compliance checker built with Go v1.24 and Gin Gonic that scores Pull Requests and displays results on a protected dashboard.

## Overview

This GitHub App validates pull requests against SRE compliance checks and provides:
- **Automatic PR Scoring**: HMAC-validated webhook processing
- **Compliance Dashboard**: Role-based access control (RBAC) with admin and viewer roles
- **In-Memory Store**: Thread-safe data storage using sync.RWMutex
- **Modern Go Features**: Uses Go 1.24's `iter` package for dashboard rendering

## Compliance Checks

| Check | Points | Description |
|-------|--------|-------------|
| Monitoring & Alerting | 30 | monitoring.yaml or alerts.ts present |
| Documentation | 10 | README.md present |
| Kubernetes Config | 40 | k8s/ folder with resource limits |
| Health Checks | 20 | healthcheck in docker-compose or manifests |
| **Total** | **100** | |

## Project Structure

```
.
├── main.go                           # Application entry point
├── config.yaml                       # Configuration file
├── go.mod                            # Go module dependencies
├── internal/
│   ├── config/
│   │   └── config.go                # YAML config parsing
│   ├── handler/
│   │   ├── webhook.go               # Webhook processing + HMAC validation
│   │   └── dashboard.go             # Dashboard & auth handlers
│   ├── score/
│   │   └── scorer.go                # SRE scoring algorithm
│   └── store/
│       ├── store.go                 # Thread-safe in-memory store
│       └── errors.go                # Store error types
└── templates/
    ├── login.html                   # Login page
    └── dashboard.html               # Compliance dashboard
```

## Prerequisites

- Go 1.24 or higher
- GitHub App created with:
  - Webhook secret configured
  - Private key downloaded
  - PR read/write permissions

## Installation & Setup

### 1. Clone Repository
```bash
cd c:\D-Drive\Developments\githubapp
```

### 2. Install Dependencies
```bash
go mod download
go mod tidy
```

### 3. Configure GitHub App

Edit `config.yaml`:
```yaml
github:
  app_id: YOUR_GITHUB_APP_ID
  webhook_secret: "your-webhook-secret"
  private_key_path: "./github_app_key.pem"
```

### 4. Place GitHub App Private Key
```bash
# Copy your GitHub App's private key
cp ~/Downloads/github_app_key.pem ./github_app_key.pem
chmod 600 github_app_key.pem
```

### 5. Configure Users

Edit `config.yaml` to change default credentials:
```yaml
auth:
  admin:
    - username: "admin"
      password: "secure-password"
  viewer:
    - username: "viewer"
      password: "viewer-password"
```

## Running the Application

### Development Mode
```bash
go run main.go
```

### Build Binary
```bash
go build -o sre-compliance-checker
./sre-compliance-checker
```

Server will start at: `http://localhost:8080`

## API Endpoints

### Public Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/login` | Login page |
| POST | `/login` | Process login |
| POST | `/webhook` | GitHub webhook receiver |

### Protected Endpoints (Requires Auth)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/dashboard` | Compliance dashboard |
| POST | `/api/delete-report` | Delete report (admin only) |
| GET | `/logout` | Logout |

## Authentication

The app supports two authentication methods:

### 1. Form Login
Navigate to `http://localhost:8080/login` and enter credentials.

### 2. HTTP Basic Auth (for API calls)
```bash
curl -u admin:admin-secure-password-change-me http://localhost:8080/dashboard
```

## RBAC Roles

### Admin Role
- View all compliance reports
- Delete reports
- Full dashboard access

### Viewer Role
- View all compliance reports
- Read-only access
- No delete functionality

## Webhook Configuration

### GitHub Webhook Setup

1. Go to your GitHub App settings
2. Set **Webhook URL**: `https://your-domain.com/webhook`
3. Set **Webhook Secret**: (use the one in config.yaml)
4. Select events: **Pull Requests**
5. Ensure **Active** is checked

### Payload Example
```json
{
  "action": "opened",
  "pull_request": {
    "number": 42,
    "title": "Add monitoring checks",
    "user": { "login": "developer" }
  },
  "repository": {
    "name": "api-service",
    "owner": { "login": "acme-corp" }
  }
}
```

## Security Features

### HMAC SHA256 Signature Validation
Every webhook payload is validated using HMAC SHA256 with the configured webhook secret. Invalid signatures are rejected with 401 Unauthorized.

### Authentication Middleware
Protected routes verify user credentials via:
- Session cookies (for web UI)
- Basic Auth (for API calls)

### Secure File Handling
Uses Go 1.24 standard library (`os.ReadFile`, `os.Open`) for secure file operations with proper error handling.

## Thread-Safe Data Store

The in-memory store uses `sync.RWMutex` for concurrent access:
- Multiple goroutines can safely read reports
- Write operations are serialized
- Reports are deep-copied to prevent external modifications

## Go 1.24 Features Used

### `iter` Package
The dashboard uses Go 1.24's `iter.Seq` for efficient iteration over reports:
```go
for report := range dh.store.All() {
    // Process report
}
```

## Sample Data

The application initializes 3 sample compliance reports on startup for demonstration:
- `acme-corp/api-service` - Score: 80/100
- `acme-corp/web-frontend` - Score: 60/100
- `acme-corp/data-pipeline` - Score: 100/100

## Dashboard Features

### Report Display
- Repository name with pull request number
- Author information
- Compliance score with percentage
- Breakdown of individual checks (✅ pass / ❌ fail)
- Timestamp of report generation

### Admin Features
- Delete individual reports
- Confirmation dialog for safety

### Statistics
- Total reports count
- Maximum possible score display

## Environment Variables

(Optional) Override config with environment variables:
```bash
export GH_APP_ID=12345
export GH_WEBHOOK_SECRET=your-secret
```

## Error Handling

All errors are properly handled with:
- Detailed error messages in logs
- Appropriate HTTP status codes (400, 401, 403, 500)
- JSON error responses for API calls

## Logging

Application logs are printed to stdout:
```
🚀 SRE Compliance Checker starting on localhost:8080
📊 Dashboard: http://localhost:8080/login
🪝 Webhook: http://localhost:8080/webhook
✓ Initialized 3 sample compliance reports
```

## Testing

### Webhook Testing with curl
```bash
curl -X POST http://localhost:8080/webhook \
  -H "X-GitHub-Event: pull_request" \
  -H "X-Hub-Signature-256: sha256=SIGNATURE" \
  -d @webhook_payload.json
```

### Dashboard Testing
1. Navigate to http://localhost:8080/login
2. Use demo credentials (admin/admin-secure-password-change-me)
3. View compliance reports
4. (As admin) Delete a report

## Production Deployment

For production deployment:

1. **Update config.yaml**
   - Use strong webhook secret
   - Update all user passwords
   - Configure actual GitHub App credentials

2. **Environment Variables**
   - Store sensitive values in environment
   - Load from `.env` file (not committed to git)

3. **HTTPS**
   - Set up reverse proxy (nginx, Caddy)
   - Use Let's Encrypt for SSL certificates

4. **Monitoring**
   - Add logging service (ELK, Datadog)
   - Monitor `/health` endpoint

5. **Database** (if needed)
   - Current implementation uses in-memory store
   - For persistence, integrate PostgreSQL/MongoDB

## Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## License

This project is provided as-is for demonstration purposes.

## Support

For issues or questions, please create an issue in the repository.

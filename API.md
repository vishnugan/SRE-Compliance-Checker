# API Documentation

## Base URL

```
http://localhost:8080
```

## Authentication

### Form-Based Login

**Endpoint**: `POST /login`

Login using form credentials.

**Request**:
```http
POST /login HTTP/1.1
Host: localhost:8080
Content-Type: application/x-www-form-urlencoded

username=admin&password=admin-secure-password-change-me
```

**Response** (Success - 302 Redirect):
```http
HTTP/1.1 302 Found
Location: /dashboard
Set-Cookie: auth_user=admin; Path=/; HttpOnly
Set-Cookie: auth_role=admin; Path=/; HttpOnly
```

**Response** (Failure - 401):
```html
HTTP/1.1 401 Unauthorized
Content-Type: text/html

<!-- Login page with error message -->
```

### HTTP Basic Authentication

Use Basic Auth for API calls:

```bash
curl -u username:password http://localhost:8080/dashboard
```

Base64 encoded: `base64(username:password)`

## Public Endpoints

### Health Check

**Endpoint**: `GET /health`

Check if the service is running.

**Response**:
```json
{
  "status": "healthy",
  "timestamp": 1707724200
}
```

### Login Page

**Endpoint**: `GET /login`

Render the login page.

**Response**: HTML login form

### Webhook

**Endpoint**: `POST /webhook`

Receive GitHub webhook events for pull requests.

**Headers**:
```
X-GitHub-Event: pull_request
X-Hub-Signature-256: sha256=<HMAC_SHA256_SIGNATURE>
Content-Type: application/json
```

**Request Body**:
```json
{
  "action": "opened",
  "pull_request": {
    "number": 42,
    "title": "Add monitoring",
    "user": {
      "login": "developer"
    }
  },
  "repository": {
    "name": "api-service",
    "owner": {
      "login": "acme-corp"
    }
  }
}
```

**Response** (Success - 200):
```json
{
  "message": "webhook processed successfully",
  "score": 80,
  "maxScore": 100
}
```

**Response** (Invalid Signature - 401):
```json
{
  "error": "invalid signature"
}
```

**Response** (Parse Error - 400):
```json
{
  "error": "failed to parse payload"
}
```

## Protected Endpoints

*All protected endpoints require authentication (session cookie or HTTP Basic Auth)*

### Dashboard

**Endpoint**: `GET /dashboard`

Render the compliance dashboard with all reports.

**Authentication**: Required (admin or viewer)

**Response** (200 - HTML):
```html
<!-- Dashboard page with compliance reports -->
```

**Response** (401 - Unauthorized):
```html
<!-- Login page -->
```

### Delete Report

**Endpoint**: `POST /api/delete-report`

Delete a compliance report (admin only).

**Authentication**: Required (admin role only)

**Request**:
```json
{
  "repoName": "acme-corp/api-service",
  "prNumber": 42
}
```

**Response** (Success - 200):
```json
{
  "message": "deleted",
  "deleted": 1
}
```

**Response** (Insufficient Permissions - 403):
```json
{
  "error": "insufficient permissions"
}
```

**Response** (Not Authenticated - 401):
```json
{
  "error": "not authenticated"
}
```

### Logout

**Endpoint**: `GET /logout`

Clear authentication cookies and redirect to login.

**Authentication**: Not required (clears any session)

**Response** (302 Redirect):
```http
HTTP/1.1 302 Found
Location: /login
Set-Cookie: auth_user=; Max-Age=-1; Path=/
Set-Cookie: auth_role=; Max-Age=-1; Path=/
```

## Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 302 | Redirect (Login/Logout) |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden (Insufficient Permissions) |
| 500 | Internal Server Error |

## Rate Limiting

Currently no rate limiting implemented. For production, consider implementing:
- Per-IP rate limiting for webhooks
- Per-user rate limiting for API calls

## CORS

CORS is not enabled by default. To add CORS support, modify `main.go`:

```go
import "github.com/gin-contrib/cors"

router.Use(cors.Default())
```

## Webhook Signature Verification

All webhook payloads are verified using HMAC SHA256:

```
Signature = sha256=<HEX(HMAC_SHA256(payload, webhook_secret))>
```

Example in Node.js:
```javascript
const crypto = require('crypto');
const signature = 'sha256=' + crypto
  .createHmac('sha256', webhookSecret)
  .update(payload)
  .digest('hex');
```

## Error Responses

All error responses follow this format:

```json
{
  "error": "description of the error"
}
```

## Sample Compliance Report

The API returns compliance reports in this format:

```json
{
  "repoName": "acme-corp/api-service",
  "prNumber": 42,
  "author": "developer",
  "score": 80,
  "maxScore": 100,
  "percentage": 80,
  "timestamp": "2024-02-12 10:30:00",
  "breakdown": {
    "Monitoring & Alerting": true,
    "Documentation": true,
    "Kubernetes Configuration": false,
    "Health Checks": true
  },
  "checkDetails": {
    "Monitoring & Alerting": 30,
    "Documentation": 10,
    "Kubernetes Configuration": 0,
    "Health Checks": 20
  }
}
```

## Testing with cURL

### Test Webhook
```bash
curl -X POST http://localhost:8080/webhook \
  -H "X-GitHub-Event: pull_request" \
  -H "X-Hub-Signature-256: sha256=YOUR_SIGNATURE_HERE" \
  -H "Content-Type: application/json" \
  -d @webhook_payload_example.json
```

### Test Basic Auth
```bash
curl -u admin:admin-secure-password-change-me \
  http://localhost:8080/dashboard
```

### Test Health Check
```bash
curl http://localhost:8080/health
```

## Rate Limiting (Future)

When implementing rate limiting:
```go
// Webhook: 100 requests per minute per IP
// API: 1000 requests per minute per user
// Dashboard: 10 requests per second per session
```

## Pagination (Future)

For dashboard with many reports, implement pagination:

```json
{
  "reports": [...],
  "pagination": {
    "page": 1,
    "perPage": 50,
    "total": 150,
    "totalPages": 3
  }
}
```

## API Versioning

Current version: **v0.1.0**

Future versions will be available at:
- `/api/v1/dashboard`
- `/api/v1/reports`

## Support

For API issues or feature requests, please open an issue on the repository.

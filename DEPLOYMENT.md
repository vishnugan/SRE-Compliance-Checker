# Production Deployment Guide

## Pre-Deployment Checklist

- [ ] Go 1.24 installed on server
- [ ] GitHub App created with proper permissions
- [ ] Webhook secret saved securely
- [ ] Private key (.pem) obtained from GitHub
- [ ] SSL/TLS certificate obtained (Let's Encrypt)
- [ ] Reverse proxy configured (nginx/Caddy)
- [ ] Database planned (if moving beyond in-memory)
- [ ] Monitoring/logging service set up
- [ ] Backup strategy in place

## Deployment Options

### Option 1: Docker (Recommended)

#### Build Container

```bash
docker build -t sre-compliance-checker:1.0.0 .
```

#### Push to Registry

```bash
docker tag sre-compliance-checker:1.0.0 your-registry/sre-compliance-checker:1.0.0
docker push your-registry/sre-compliance-checker:1.0.0
```

#### Docker Compose (Production)

Create `docker-compose.prod.yaml`:

```yaml
version: '3.8'

services:
  app:
    image: your-registry/sre-compliance-checker:1.0.0
    container_name: sre-compliance-checker
    ports:
      - "8080:8080"
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - ./github_app_key.pem:/app/github_app_key.pem:ro
      - ./templates:/app/templates:ro
      - logs:/app/logs
    environment:
      - GIN_MODE=release
      - LOG_LEVEL=info
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
    security_opt:
      - no-new-privileges:true
    cap_drop:
      - ALL
    cap_add:
      - NET_BIND_SERVICE

  nginx:
    image: nginx:alpine
    container_name: sre-compliance-nginx
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf:ro
      - ./ssl:/etc/nginx/ssl:ro
      - ./dhparam.pem:/etc/nginx/dhparam.pem:ro
    depends_on:
      - app
    restart: unless-stopped

volumes:
  logs:
```

### Option 2: Kubernetes

Create `k8s/deployment.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: sre-compliance-checker
  namespace: sre-tools
spec:
  replicas: 3
  selector:
    matchLabels:
      app: sre-compliance-checker
  template:
    metadata:
      labels:
        app: sre-compliance-checker
    spec:
      serviceAccountName: sre-compliance-checker
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000
      containers:
      - name: app
        image: your-registry/sre-compliance-checker:1.0.0
        imagePullPolicy: Always
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: GIN_MODE
          value: "release"
        - name: LOG_LEVEL
          value: "info"
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 5
        volumeMounts:
        - name: config
          mountPath: /app/config.yaml
          subPath: config.yaml
          readOnly: true
        - name: private-key
          mountPath: /app/github_app_key.pem
          subPath: github_app_key.pem
          readOnly: true
      volumes:
      - name: config
        configMap:
          name: sre-compliance-config
      - name: private-key
        secret:
          secretName: github-app-private-key
---
apiVersion: v1
kind: Service
metadata:
  name: sre-compliance-checker
  namespace: sre-tools
spec:
  selector:
    app: sre-compliance-checker
  type: ClusterIP
  ports:
  - port: 80
    targetPort: 8080
    name: http
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: sre-compliance-checker
  namespace: sre-tools
spec:
  podSelector:
    matchLabels:
      app: sre-compliance-checker
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: ingress-nginx
    ports:
    - protocol: TCP
      port: 8080
  egress:
  - to:
    - namespaceSelector: {}
    ports:
    - protocol: TCP
      port: 443
  - to:
    - podSelector:
        matchLabels:
          k8s-app: kube-dns
    ports:
    - protocol: UDP
      port: 53
```

### Option 3: Systemd (Bare Metal)

Create `/etc/systemd/system/sre-compliance-checker.service`:

```ini
[Unit]
Description=SRE Compliance Checker
After=network.target
Before=nginx.service

[Service]
Type=simple
User=sre-compliance
Group=sre-compliance
WorkingDirectory=/opt/sre-compliance-checker
ExecStart=/opt/sre-compliance-checker/sre-compliance-checker
Restart=on-failure
RestartSec=10
StandardOutput=journal
StandardError=journal

# Security
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=yes
ReadWritePaths=/opt/sre-compliance-checker/logs

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl daemon-reload
sudo systemctl enable sre-compliance-checker
sudo systemctl start sre-compliance-checker
```

## Nginx Reverse Proxy Configuration

Create `nginx.conf`:

```nginx
upstream app {
    server app:8080;
}

server {
    listen 80;
    server_name _;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl http2;
    server_name compliance.example.com;

    # SSL Configuration
    ssl_certificate /etc/nginx/ssl/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/key.pem;
    ssl_dhparam /etc/nginx/dhparam.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;

    # Security Headers
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;

    # Logging
    access_log /var/log/nginx/compliance-access.log;
    error_log /var/log/nginx/compliance-error.log;

    client_max_body_size 10M;
    client_body_timeout 10s;
    client_header_timeout 10s;
    keepalive_timeout 5s 5s;
    send_timeout 10s;

    location / {
        proxy_pass http://app;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;

        # Timeouts
        proxy_connect_timeout 10s;
        proxy_send_timeout 10s;
        proxy_read_timeout 10s;
    }

    # Webhook endpoint with rate limiting
    location /webhook {
        limit_req zone=webhook burst=10 nodelay;
        proxy_pass http://app;
    }
}

# Rate limiting zones
limit_req_zone $binary_remote_addr zone=webhook:10m rate=10r/m;
limit_req_zone $binary_remote_addr zone=general:10m rate=100r/m;
```

## Environment Configuration

### Development (.env.dev)
```
GIN_MODE=debug
LOG_LEVEL=debug
DB_LOG=true
```

### Production (.env.prod)
```
GIN_MODE=release
LOG_LEVEL=warn
AUTH_SECURE_COOKIES=true
CORS_ALLOWED_ORIGINS=https://compliance.example.com
```

## Security Hardening

### 1. Update config.yaml

Change all default credentials:

```yaml
auth:
  admin:
    - username: "admin"
      password: "$(openssl rand -base64 32)"
  viewer:
    - username: "viewer"
      password: "$(openssl rand -base64 32)"
```

### 2. Generate Strong Webhook Secret

```bash
openssl rand -base64 32
```

### 3. File Permissions

```bash
chmod 600 github_app_key.pem
chmod 600 config.yaml
chown sre-compliance:sre-compliance /opt/sre-compliance-checker -R
```

### 4. Firewall Rules

```bash
# Allow HTTPS from anywhere
sudo ufw allow 443/tcp

# Allow HTTP to redirect only
sudo ufw allow 80/tcp

# Allow SSH for management
sudo ufw allow 22/tcp

# Deny all inbound by default
sudo ufw default deny incoming
```

## SSL/TLS Setup

### Using Let's Encrypt with Certbot

```bash
sudo certbot certonly --standalone \
  -d compliance.example.com \
  -d www.compliance.example.com

sudo certbot renew --dry-run
```

### Self-Signed Certificate (Testing)

```bash
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes
```

## Database Migration (Future)

When moving to persistent storage:

```go
// Update internal/store/store.go
type Store struct {
    db *sql.DB  // PostgreSQL
}

// Implement SQL queries for CRUD operations
func (s *Store) Add(report ComplianceReport) error {
    query := `INSERT INTO compliance_reports 
        (repo_name, pr_number, author, score, max_score, breakdown, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)`
    
    return s.db.QueryRow(query, 
        report.RepoName, report.PRNumber, report.Author,
        report.Score, report.MaxScore, 
        marshalBreakdown(report.Breakdown),
        time.Now()).Scan()
}
```

## Monitoring & Logging

### Application Metrics

Add Prometheus metrics:

```go
import "github.com/prometheus/client_golang/prometheus"

var (
    webhooksReceived = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "sre_compliance_webhooks_received_total",
        },
        []string{"status"},
    )
)
```

### Log Aggregation

Send logs to ELK Stack:

```go
import "go.uber.org/zap"

logger, _ := zap.NewProduction()
defer logger.Sync()

logger.Info("webhook processed",
    zap.String("repo", repo),
    zap.Int("pr", prNumber),
    zap.Int("score", score),
)
```

### Health Monitoring

Set up alerts for:
- Service down (HTTP 500)
- High error rate (>5%)
- Slow response times (>1s)
- Memory usage > 80%
- Disk usage > 90%

## Backup Strategy

### Configuration Backup

```bash
#!/bin/bash
BACKUP_DIR=/backups/sre-compliance
mkdir -p $BACKUP_DIR

# Backup config and keys
tar -czf $BACKUP_DIR/config-$(date +%s).tar.gz \
  config.yaml github_app_key.pem

# Keep last 30 days
find $BACKUP_DIR -name "config-*.tar.gz" -mtime +30 -delete
```

### Database Backup (when applicable)

```bash
#!/bin/bash
BACKUP_DIR=/backups/sre-compliance-db
mkdir -p $BACKUP_DIR

# PostgreSQL backup
pg_dump sre_compliance | gzip > \
  $BACKUP_DIR/db-$(date +%Y%m%d-%H%M%S).sql.gz
```

## Upgrade Procedure

1. **Test in Staging**
   ```bash
   docker pull your-registry/sre-compliance-checker:2.0.0
   docker-compose -f docker-compose.staging.yaml up
   ```

2. **Backup Current State**
   ```bash
   ./backup-config.sh
   ```

3. **Rolling Update**
   ```bash
   docker-compose pull
   docker-compose up -d --no-deps --build app
   ```

4. **Verify Health**
   ```bash
   curl -I http://localhost:8080/health
   ```

5. **Rollback if Needed**
   ```bash
   docker-compose down
   docker-compose up -d
   ```

## Monitoring Checklist

- [ ] Set up health check alerts
- [ ] Configure webhook signature validation logging
- [ ] Monitor failed authentication attempts
- [ ] Track compliance score trends
- [ ] Alert on service restarts
- [ ] Monitor memory and CPU usage
- [ ] Set up log rotation
- [ ] Configure database backups

## Support & Troubleshooting

See main README.md for common issues and support.

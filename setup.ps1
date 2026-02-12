# Setup script for SRE Compliance Checker (Windows)

Write-Host "🚀 SRE Compliance Checker - Setup" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Green
Write-Host ""

# Check Go installation
$goCmd = Get-Command go -ErrorAction SilentlyContinue
if (-not $goCmd) {
    Write-Host "❌ Go is not installed. Please install Go 1.24 or higher." -ForegroundColor Red
    exit 1
}

$goVersion = (go version | Select-String -Pattern 'go[0-9.]+').Matches[0].Value
Write-Host "✓ Go version: $goVersion" -ForegroundColor Green

# Download dependencies
Write-Host ""
Write-Host "📦 Downloading dependencies..." -ForegroundColor Cyan
go mod download
go mod tidy
Write-Host "✓ Dependencies downloaded" -ForegroundColor Green

# Check if config.yaml exists
if (-not (Test-Path "config.yaml" -PathType Leaf)) {
    Write-Host ""
    Write-Host "⚠️  config.yaml not found. Using default template." -ForegroundColor Yellow
    Write-Host "   Please update it with your GitHub App credentials." -ForegroundColor Yellow
}

# Check if private key exists
if (-not (Test-Path "github_app_key.pem" -PathType Leaf)) {
    Write-Host ""
    Write-Host "⚠️  github_app_key.pem not found." -ForegroundColor Yellow
    Write-Host "   Please download your GitHub App's private key and place it here." -ForegroundColor Yellow
}

# Build the application
Write-Host ""
Write-Host "🔨 Building application..." -ForegroundColor Cyan
go build -o sre-compliance-checker.exe -v
Write-Host "✓ Build complete" -ForegroundColor Green

Write-Host ""
Write-Host "========================================" -ForegroundColor Green
Write-Host "✅ Setup complete!" -ForegroundColor Green
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Cyan
Write-Host "1. Update config.yaml with your GitHub App credentials"
Write-Host "2. Place your github_app_key.pem in the project root"
Write-Host "3. Run: go run main.go"
Write-Host ""
Write-Host "Dashboard: http://localhost:8080/login"
Write-Host "Webhook: http://localhost:8080/webhook"

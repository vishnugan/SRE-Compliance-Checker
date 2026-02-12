#!/usr/bin/env python3
"""
SRE Compliance Checker - Project Manifest

This script documents the complete project structure and all components.
"""

import os
import sys
from pathlib import Path

class ProjectManifest:
    """Document the complete SRE Compliance Checker project"""
    
    PROJECT_NAME = "SRE Compliance Checker"
    PROJECT_VERSION = "1.0.0"
    GO_VERSION = "1.24"
    MAIN_FRAMEWORK = "Gin Gonic"
    
    COMPONENTS = {
        "Core Application": [
            ("main.go", "Application entry point with Gin setup and routes"),
            ("config.yaml", "Configuration template (GitHub App, auth, scoring)"),
            ("go.mod", "Go module dependencies"),
        ],
        "Internal Packages": [
            ("internal/config/config.go", "YAML parsing and config loading"),
            ("internal/store/store.go", "Thread-safe in-memory storage with iter"),
            ("internal/store/errors.go", "Error types and constants"),
            ("internal/score/scorer.go", "SRE compliance scoring engine"),
            ("internal/handler/webhook.go", "Webhook handler with HMAC validation"),
            ("internal/handler/dashboard.go", "Dashboard and RBAC middleware"),
        ],
        "Frontend": [
            ("templates/login.html", "Modern login page with demo credentials"),
            ("templates/dashboard.html", "Role-based compliance dashboard"),
        ],
        "Documentation": [
            ("README.md", "Complete usage guide and features"),
            ("API.md", "Full REST API documentation"),
            ("DEPLOYMENT.md", "Production deployment guide"),
            ("QUICKSTART.md", "Quick start guide"),
        ],
        "DevOps": [
            ("Dockerfile", "Multi-stage Docker build"),
            ("docker-compose.yaml", "Docker Compose configuration"),
            ("Makefile", "Development task automation"),
            (".gitignore", "Git ignore patterns"),
        ],
        "Setup Scripts": [
            ("setup.sh", "Linux/macOS setup script"),
            ("setup.ps1", "Windows PowerShell setup script"),
        ],
        "Examples": [
            ("webhook_payload_example.json", "Example GitHub webhook payload"),
        ],
    }
    
    FEATURES = [
        "✅ Go 1.24 with latest standard library features",
        "✅ Gin Gonic web framework",
        "✅ HMAC SHA256 webhook signature validation",
        "✅ Thread-safe in-memory data store (sync.RWMutex)",
        "✅ Go 1.24 iter package for template iteration",
        "✅ Role-based access control (RBAC)",
        "✅ 4 configurable SRE compliance checks",
        "✅ Modern HTML5/CSS frontend",
        "✅ JSON REST API",
        "✅ Docker and Kubernetes ready",
    ]
    
    SCORING_CHECKS = [
        {
            "name": "Monitoring & Alerting",
            "points": 30,
            "files": ["monitoring.yaml", "alerts.ts"],
            "description": "Presence of monitoring configuration"
        },
        {
            "name": "Documentation",
            "points": 10,
            "files": ["README.md"],
            "description": "Project documentation"
        },
        {
            "name": "Kubernetes Configuration",
            "points": 40,
            "files": ["k8s/ folder"],
            "description": "k8s resources with defined limits"
        },
        {
            "name": "Health Checks",
            "points": 20,
            "files": ["docker-compose.yaml", "k8s manifests"],
            "description": "Liveness and readiness checks"
        },
    ]
    
    ENDPOINTS = [
        ("GET", "/health", "Public", "Health check"),
        ("GET", "/login", "Public", "Login page"),
        ("POST", "/login", "Public", "Process login"),
        ("POST", "/webhook", "Public", "GitHub webhook receiver"),
        ("GET", "/dashboard", "Protected", "Compliance dashboard"),
        ("POST", "/api/delete-report", "Protected (Admin)", "Delete report"),
        ("GET", "/logout", "Protected", "Logout"),
    ]
    
    def print_header(self):
        print(f"\n{'='*80}")
        print(f"{self.PROJECT_NAME} v{self.PROJECT_VERSION}")
        print(f"{'='*80}")
        print(f"Built with: Go {self.GO_VERSION} + {self.MAIN_FRAMEWORK}\n")
    
    def print_features(self):
        print("Features:")
        for feature in self.FEATURES:
            print(f"  {feature}")
        print()
    
    def print_components(self):
        print("Project Structure:")
        for category, files in self.COMPONENTS.items():
            print(f"\n  {category}:")
            for filename, description in files:
                print(f"    • {filename}")
                print(f"      └─ {description}")
    
    def print_scoring(self):
        print("\n\nCompliance Scoring System:")
        total = 0
        for check in self.SCORING_CHECKS:
            print(f"\n  {check['name']} (+{check['points']} pts)")
            print(f"    Files: {', '.join(check['files'])}")
            print(f"    {check['description']}")
            total += check['points']
        print(f"\n  TOTAL POSSIBLE: {total} points")
    
    def print_endpoints(self):
        print("\n\nAPI Endpoints:")
        for method, path, type_, desc in self.ENDPOINTS:
            print(f"  {method:6} {path:20} [{type_:20}] - {desc}")
    
    def print_startup(self):
        print("\n\nQuick Start:")
        print("  1. go mod download")
        print("  2. Update config.yaml")
        print("  3. Place github_app_key.pem")
        print("  4. go run main.go")
        print("  5. Open http://localhost:8080/login")
    
    def print_authentication(self):
        print("\n\nAuthentication:")
        print("  Admin:  admin / admin-secure-password-change-me")
        print("  Viewer: viewer / viewer-password-change-me")
        print("  (Change these in config.yaml for production!)")
    
    def print_key_go_features(self):
        print("\n\nGo 1.24 Features Used:")
        print("  • iter package: Dashboard template iteration")
        print("  • os.ReadFile: Secure file handling")
        print("  • sync.RWMutex: Thread-safe data store")
        print("  • Standard library improvements")
    
    def print_footer(self):
        print(f"\n{'='*80}")
        print("Documentation: See README.md, API.md, and DEPLOYMENT.md")
        print(f"{'='*80}\n")
    
    def run(self):
        self.print_header()
        self.print_features()
        self.print_components()
        self.print_scoring()
        self.print_endpoints()
        self.print_authentication()
        self.print_key_go_features()
        self.print_startup()
        self.print_footer()

if __name__ == "__main__":
    manifest = ProjectManifest()
    manifest.run()

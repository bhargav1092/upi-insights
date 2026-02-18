#!/bin/bash

# UPI Insights - One-Click Deployment Script
# This script helps you deploy to various platforms

echo "╔═══════════════════════════════════════════════════════════╗"
echo "║                                                           ║"
echo "║       🚀 UPI Financial Insights - Deployment             ║"
echo "║                                                           ║"
echo "╚═══════════════════════════════════════════════════════════╝"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed"
    echo "Please install Go from: https://golang.org/dl/"
    exit 1
fi

echo "✅ Go is installed"
echo ""

# Menu
echo "Choose your deployment platform:"
echo ""
echo "1. Railway.app (Easiest - requires Railway CLI)"
echo "2. Fly.io (Recommended - requires Fly CLI)"
echo "3. Docker (Build container locally)"
echo "4. Binary (Build standalone binary)"
echo "5. Local Server (Start server now)"
echo ""
read -p "Enter choice (1-5): " choice

case $choice in
    1)
        echo ""
        echo "📦 Deploying to Railway.app..."
        echo ""
        
        if ! command -v railway &> /dev/null; then
            echo "❌ Railway CLI not installed"
            echo "Install with: npm install -g @railway/cli"
            exit 1
        fi
        
        echo "Logging in to Railway..."
        railway login
        
        echo "Initializing project..."
        railway init
        
        echo "Deploying..."
        railway up
        
        echo ""
        echo "✅ Deployment complete!"
        echo "Get your URL with: railway domain"
        ;;
        
    2)
        echo ""
        echo "📦 Deploying to Fly.io..."
        echo ""
        
        if ! command -v flyctl &> /dev/null; then
            echo "❌ Fly CLI not installed"
            echo "Install with: curl -L https://fly.io/install.sh | sh"
            exit 1
        fi
        
        echo "Logging in to Fly.io..."
        flyctl auth login
        
        echo "Launching app..."
        flyctl launch --now
        
        echo ""
        echo "✅ Deployment complete!"
        echo "Your app is live!"
        ;;
        
    3)
        echo ""
        echo "🐳 Building Docker container..."
        echo ""
        
        if ! command -v docker &> /dev/null; then
            echo "❌ Docker not installed"
            echo "Install from: https://docker.com"
            exit 1
        fi
        
        echo "Building image..."
        docker build -t upi-insights:latest .
        
        echo ""
        echo "✅ Docker image built!"
        echo ""
        echo "Run with:"
        echo "  docker run -d -p 8080:8080 --name upi-insights upi-insights:latest"
        echo ""
        echo "Then visit: http://localhost:8080"
        ;;
        
    4)
        echo ""
        echo "🔨 Building standalone binary..."
        echo ""
        
        echo "Installing dependencies..."
        go mod download
        
        echo "Building binary..."
        go build -o upi-insights -ldflags="-s -w" .
        
        echo ""
        echo "✅ Binary built successfully!"
        echo ""
        echo "File: ./upi-insights"
        echo "Size: $(du -h upi-insights | cut -f1)"
        echo ""
        echo "Run with: ./upi-insights --server"
        ;;
        
    5)
        echo ""
        echo "🚀 Starting local server..."
        echo ""
        
        echo "Installing dependencies..."
        go mod download
        
        echo ""
        echo "Starting server on http://localhost:8080"
        echo ""
        
        go run . --server
        ;;
        
    *)
        echo "❌ Invalid choice"
        exit 1
        ;;
esac

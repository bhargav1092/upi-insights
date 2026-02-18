#!/bin/bash

# UPI Insights - Railway Deployment Script
# This script guides you through deploying to Railway.app

set -e

echo "╔═══════════════════════════════════════════════════════════╗"
echo "║                                                           ║"
echo "║     🚀 UPI Insights - Railway Deployment Guide           ║"
echo "║                                                           ║"
echo "╚═══════════════════════════════════════════════════════════╝"
echo ""

# Check if Railway CLI is installed
if ! command -v railway &> /dev/null; then
    echo "❌ Railway CLI is not installed"
    echo ""
    echo "📦 Installing Railway CLI..."
    echo ""
    echo "Run this command:"
    echo "  npm install -g @railway/cli"
    echo ""
    echo "Or on macOS:"
    echo "  brew install railway"
    echo ""
    echo "After installation, run this script again!"
    exit 1
fi

echo "✅ Railway CLI found!"
echo ""

# Check if logged in
echo "🔑 Checking Railway authentication..."
if ! railway whoami &> /dev/null; then
    echo "❌ Not logged in to Railway"
    echo ""
    echo "Please login with:"
    echo "  railway login"
    echo ""
    echo "Then run this script again!"
    exit 1
fi

echo "✅ Logged in to Railway"
echo ""

# Check if git repository exists
if [ ! -d .git ]; then
    echo "📦 Initializing git repository..."
    git init
    git add .
    git commit -m "Initial commit - UPI Insights"
    echo "✅ Git repository initialized"
    echo ""
fi

# Initialize Railway project if needed
echo "🚂 Setting up Railway project..."
echo ""
echo "Choose an option:"
echo "  1) Create new Railway project"
echo "  2) Link to existing Railway project"
echo ""
read -p "Enter choice (1 or 2): " choice

if [ "$choice" = "1" ]; then
    echo ""
    echo "Creating new Railway project..."
    railway init
elif [ "$choice" = "2" ]; then
    echo ""
    echo "Linking to existing project..."
    railway link
else
    echo "Invalid choice. Exiting."
    exit 1
fi

echo ""
echo "✅ Railway project configured"
echo ""

# Deploy
echo "🚀 Deploying to Railway..."
echo ""
railway up

echo ""
echo "╔═══════════════════════════════════════════════════════════╗"
echo "║                                                           ║"
echo "║     ✅ Deployment Started Successfully!                   ║"
echo "║                                                           ║"
echo "╚═══════════════════════════════════════════════════════════╝"
echo ""

# Set environment variables
echo "🔐 Setting up authentication..."
echo ""
echo "Enter username for login (press Enter for 'admin'):"
read -p "Username: " auth_user
auth_user=${auth_user:-admin}

echo ""
echo "Enter password (IMPORTANT - use a strong password!):"
read -s -p "Password: " auth_pass
echo ""

if [ -z "$auth_pass" ]; then
    echo ""
    echo "⚠️  Warning: No password set! Using default 'changeme123'"
    echo "   You should change this immediately!"
    auth_pass="changeme123"
fi

echo ""
echo "Setting environment variables..."
railway variables set AUTH_USER="$auth_user"
railway variables set AUTH_PASS="$auth_pass"
railway variables set PORT="8080"

echo ""
echo "✅ Environment variables set"
echo ""

# Get the URL
echo "🌐 Getting your application URL..."
echo ""

# Wait a moment for deployment to register
sleep 3

echo "Your application is deploying!"
echo ""
echo "To check deployment status:"
echo "  railway status"
echo ""
echo "To view logs:"
echo "  railway logs"
echo ""
echo "To open your app:"
echo "  railway open"
echo ""

echo "╔═══════════════════════════════════════════════════════════╗"
echo "║                                                           ║"
echo "║     🎉 Deployment Complete!                               ║"
echo "║                                                           ║"
echo "╚═══════════════════════════════════════════════════════════╝"
echo ""
echo "📝 Next Steps:"
echo ""
echo "1. Wait 1-2 minutes for deployment to complete"
echo "2. Run: railway open"
echo "3. Share your URL with your team"
echo "4. Login with:"
echo "   Username: $auth_user"
echo "   Password: (the one you just set)"
echo ""
echo "📊 Share this with your team:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Hi team! 👋"
echo ""
echo "Analyze your UPI transactions instantly at:"
echo "🔗 (Run 'railway open' to get your URL)"
echo ""
echo "Login: $auth_user / [password you set]"
echo ""
echo "Just drag & drop your bank statement PDF!"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "💡 Useful Commands:"
echo "  railway open     - Open your app in browser"
echo "  railway logs     - View application logs"
echo "  railway status   - Check deployment status"
echo "  railway up       - Deploy new changes"
echo ""
echo "Happy analyzing! 💰📊"

#!/bin/bash

# UPI Financial Insights - Test Script
# This script demonstrates how to use the analyzer

echo "🚀 UPI Financial Insights Analyzer"
echo "=================================="
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Error: Go is not installed"
    echo "Please install Go from https://golang.org/dl/"
    exit 1
fi

echo "✅ Go is installed"
echo ""

# Check if PDF file is provided
if [ $# -eq 0 ]; then
    echo "❌ Error: No PDF file provided"
    echo ""
    echo "Usage: ./run.sh <path-to-pdf>"
    echo "Example: ./run.sh transactions.pdf"
    echo ""
    echo "Your PDF should contain UPI transaction data with:"
    echo "  - Transaction dates"
    echo "  - Amounts (with ₹ or Rs. prefix)"
    echo "  - Merchant/payee descriptions"
    exit 1
fi

PDF_FILE="$1"

# Check if file exists
if [ ! -f "$PDF_FILE" ]; then
    echo "❌ Error: File '$PDF_FILE' not found"
    exit 1
fi

echo "📄 PDF File: $PDF_FILE"
echo ""

# Install dependencies
echo "📦 Installing dependencies..."
go mod download
echo ""

# Run the analyzer
echo "🔍 Analyzing transactions..."
echo "=================================="
echo ""

go run . "$PDF_FILE"

# Check if outputs were generated
echo ""
echo "=================================="
echo "📊 Analysis Complete!"
echo ""

if [ -f "financial_insights.json" ]; then
    echo "✅ JSON report: financial_insights.json"
fi

if [ -f "dashboard.html" ]; then
    echo "✅ HTML dashboard: dashboard.html"
    echo ""
    echo "💡 Tip: Open dashboard.html in your browser to view interactive charts"
fi

echo ""
echo "=================================="

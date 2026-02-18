package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <pdf-file-path>")
		fmt.Println("       go run . --sample  (to test with sample data)")
		fmt.Println("       go run . --server  (to start web upload server)")
		fmt.Println("")
		fmt.Println("Example: go run . transactions.pdf")
		os.Exit(1)
	}

	// Check for server mode
	if os.Args[1] == "--server" {
		StartUploadServer()
		return
	}

	// Check if running with sample data
	if os.Args[1] == "--sample" || os.Args[1] == "-s" {
		TestWithSampleData()
		return
	}

	pdfPath := os.Args[1]

	// Process the PDF
	processPDF(pdfPath)
}

func processPDF(pdfPath string) {
	// Check file size
	fileInfo, err := os.Stat(pdfPath)
	if err != nil {
		log.Fatalf("Error accessing file: %v", err)
	}

	fileSize := fileInfo.Size()
	fmt.Printf("📄 File: %s\n", pdfPath)
	fmt.Printf("📊 Size: %s\n\n", formatFileSize(fileSize))

	if fileSize > 100*1024*1024 { // 100MB
		fmt.Println("⚠️  Warning: Large file detected. This may take a while...")
	}

	// Parse PDF and extract transactions
	fmt.Println("📄 Extracting transactions from PDF...")
	transactions, err := ExtractTransactionsFromPDF(pdfPath)
	if err != nil {
		log.Fatalf("Error extracting transactions: %v", err)
	}

	fmt.Printf("✅ Extracted %d transactions\n\n", len(transactions))

	if len(transactions) == 0 {
		fmt.Println("⚠️  No transactions found in PDF. Please check:")
		fmt.Println("   - PDF contains text (not scanned images)")
		fmt.Println("   - PDF has transaction data with dates and amounts")
		fmt.Println("   - PDF is not password-protected")
		return
	}

	// Analyze transactions
	fmt.Println("🔍 Analyzing transaction patterns...")
	insights := AnalyzeTransactions(transactions)

	// Print insights
	PrintInsights(insights)

	// Generate JSON report
	fmt.Println("\n💾 Generating JSON report...")
	if err := GenerateJSONReport(insights, "financial_insights.json"); err != nil {
		log.Printf("Warning: Could not generate JSON report: %v", err)
	} else {
		fmt.Println("✅ Report saved to: financial_insights.json")
	}

	// Generate HTML dashboard
	fmt.Println("🌐 Generating HTML dashboard...")
	if err := GenerateHTMLDashboard(insights, "dashboard.html"); err != nil {
		log.Printf("Warning: Could not generate HTML dashboard: %v", err)
	} else {
		fmt.Println("✅ Dashboard saved to: dashboard.html")
	}
}

func GenerateJSONReport(insights *FinancialInsights, filename string) error {
	data, err := json.MarshalIndent(insights, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func formatFileSize(size int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case size >= GB:
		return fmt.Sprintf("%.2f GB", float64(size)/float64(GB))
	case size >= MB:
		return fmt.Sprintf("%.2f MB", float64(size)/float64(MB))
	case size >= KB:
		return fmt.Sprintf("%.2f KB", float64(size)/float64(KB))
	default:
		return fmt.Sprintf("%d bytes", size)
	}
}

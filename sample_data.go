package main

import (
	"fmt"
	"math/rand"
	"time"
)

// GenerateSampleTransactions creates sample transaction data for testing
func GenerateSampleTransactions() []Transaction {
	rand.Seed(time.Now().UnixNano())

	var transactions []Transaction
	startDate := time.Now().AddDate(0, -6, 0) // 6 months ago

	merchants := map[string]struct {
		category string
		minAmt   float64
		maxAmt   float64
	}{
		"Zomato Food Order":    {"Food & Dining", 200, 800},
		"Swiggy Delivery":      {"Food & Dining", 150, 600},
		"McDonald's":           {"Food & Dining", 100, 400},
		"Starbucks Coffee":     {"Food & Dining", 200, 500},
		"Uber Ride":            {"Transportation", 50, 300},
		"Ola Cab":              {"Transportation", 60, 350},
		"Metro Card Recharge":  {"Transportation", 200, 500},
		"Amazon Purchase":      {"Shopping", 300, 5000},
		"Flipkart Order":       {"Shopping", 400, 3000},
		"Myntra Fashion":       {"Shopping", 500, 2500},
		"Netflix Subscription": {"Subscriptions", 199, 649},
		"Spotify Premium":      {"Subscriptions", 119, 119},
		"Amazon Prime":         {"Subscriptions", 129, 1499},
		"Electricity Bill":     {"Bills & Utilities", 800, 2000},
		"Mobile Recharge":      {"Bills & Utilities", 200, 500},
		"Broadband Bill":       {"Bills & Utilities", 500, 1200},
		"Apollo Pharmacy":      {"Healthcare", 100, 1000},
		"PVR Cinemas":          {"Entertainment", 200, 600},
		"Salary Credit":        {"Income", 50000, 50000},
	}

	// Generate transactions for 6 months
	currentDate := startDate
	for currentDate.Before(time.Now()) {
		// Random number of transactions per day (0-5)
		numTxns := rand.Intn(6)

		for i := 0; i < numTxns; i++ {
			// Pick a random merchant
			merchantNames := make([]string, 0, len(merchants))
			for name := range merchants {
				merchantNames = append(merchantNames, name)
			}
			merchantName := merchantNames[rand.Intn(len(merchantNames))]
			merchantInfo := merchants[merchantName]

			// Generate amount within range
			amount := merchantInfo.minAmt + rand.Float64()*(merchantInfo.maxAmt-merchantInfo.minAmt)

			// Determine if credit or debit
			txnType := "debit"
			if merchantInfo.category == "Income" {
				txnType = "credit"
			} else {
				amount = -amount
			}

			transaction := Transaction{
				Date:        currentDate.Add(time.Duration(rand.Intn(24)) * time.Hour),
				Description: merchantName,
				Amount:      amount,
				Type:        txnType,
				Category:    merchantInfo.category,
			}

			transactions = append(transactions, transaction)
		}

		currentDate = currentDate.AddDate(0, 0, 1)
	}

	// Add monthly salary
	salaryDate := startDate
	for i := 0; i < 6; i++ {
		transactions = append(transactions, Transaction{
			Date:        salaryDate.AddDate(0, i, 0),
			Description: "Salary Credit",
			Amount:      50000,
			Type:        "credit",
			Category:    "Income",
		})
	}

	return transactions
}

// TestWithSampleData runs the analyzer with generated sample data
func TestWithSampleData() {
	fmt.Println("🎲 Generating sample transaction data...")
	transactions := GenerateSampleTransactions()

	fmt.Printf("✅ Generated %d transactions\n\n", len(transactions))

	// Analyze transactions
	fmt.Println("🔍 Analyzing transaction patterns...")
	insights := AnalyzeTransactions(transactions)

	// Print insights
	PrintInsights(insights)

	// Generate reports
	fmt.Println("\n💾 Generating reports...")
	if err := GenerateJSONReport(insights, "sample_insights.json"); err != nil {
		fmt.Printf("Warning: Could not generate JSON report: %v\n", err)
	} else {
		fmt.Println("✅ Sample JSON report: sample_insights.json")
	}

	if err := GenerateHTMLDashboard(insights, "sample_dashboard.html"); err != nil {
		fmt.Printf("Warning: Could not generate HTML dashboard: %v\n", err)
	} else {
		fmt.Println("✅ Sample HTML dashboard: sample_dashboard.html")
	}
}

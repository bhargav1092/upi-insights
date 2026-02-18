package main

import (
	"math"
	"sort"
)

// AnalyzeTransactions performs comprehensive analysis on transactions
func AnalyzeTransactions(transactions []Transaction) *FinancialInsights {
	insights := &FinancialInsights{
		Transactions: transactions,
	}

	// Sort transactions by date
	sort.Slice(transactions, func(i, j int) bool {
		return transactions[i].Date.Before(transactions[j].Date)
	})

	// Analyze monthly trends
	insights.MonthlyTrend = analyzeMonthlyTrend(transactions)

	// Analyze category breakdown
	insights.CategoryBreakdown = analyzeCategoryBreakdown(transactions)

	// Analyze top merchants
	insights.TopMerchants = analyzeTopMerchants(transactions)

	// Detect recurring payments
	insights.RecurringPayments = detectRecurringPayments(transactions)

	// Detect anomalies
	insights.Anomalies = detectAnomalies(transactions)

	// Calculate overall stats
	insights.Stats = calculateStats(transactions)

	// Analyze spending trend
	insights.SpendingTrend = analyzeSpendingTrend(insights.MonthlyTrend)

	// Calculate savings rate
	if insights.Stats.TotalIncome > 0 {
		insights.SavingsRate = (insights.Stats.NetCashflow / insights.Stats.TotalIncome) * 100
	}

	return insights
}

// analyzeMonthlyTrend calculates income, expenses, and net for each month
func analyzeMonthlyTrend(transactions []Transaction) []MonthlyData {
	monthlyMap := make(map[string]*MonthlyData)

	for _, txn := range transactions {
		monthKey := txn.Date.Format("2006-01")

		if _, exists := monthlyMap[monthKey]; !exists {
			monthlyMap[monthKey] = &MonthlyData{Month: monthKey}
		}

		if txn.Amount > 0 {
			if txn.Category == "Income" {
				monthlyMap[monthKey].Income += txn.Amount
			}
		} else {
			monthlyMap[monthKey].Expenses += math.Abs(txn.Amount)
		}
	}

	// Calculate net and sort
	var result []MonthlyData
	for _, data := range monthlyMap {
		data.Net = data.Income - data.Expenses
		result = append(result, *data)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Month < result[j].Month
	})

	return result
}

// analyzeCategoryBreakdown groups spending by category
func analyzeCategoryBreakdown(transactions []Transaction) []CategoryBreakdown {
	categoryMap := make(map[string]*CategoryBreakdown)

	for _, txn := range transactions {
		if txn.Amount < 0 {
			category := txn.Category
			if _, exists := categoryMap[category]; !exists {
				categoryMap[category] = &CategoryBreakdown{Category: category}
			}
			categoryMap[category].Amount += math.Abs(txn.Amount)
			categoryMap[category].Count++
		}
	}

	var result []CategoryBreakdown
	for _, data := range categoryMap {
		result = append(result, *data)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Amount > result[j].Amount
	})

	return result
}

// analyzeTopMerchants finds merchants with highest spending
func analyzeTopMerchants(transactions []Transaction) []MerchantSpending {
	merchantMap := make(map[string]*MerchantSpending)

	for _, txn := range transactions {
		if txn.Amount < 0 {
			merchant := txn.Description
			if _, exists := merchantMap[merchant]; !exists {
				merchantMap[merchant] = &MerchantSpending{Merchant: merchant}
			}
			merchantMap[merchant].Amount += math.Abs(txn.Amount)
			merchantMap[merchant].Count++
		}
	}

	var result []MerchantSpending
	for _, data := range merchantMap {
		result = append(result, *data)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Amount > result[j].Amount
	})

	// Return top 15
	if len(result) > 15 {
		result = result[:15]
	}

	return result
}

// detectRecurringPayments identifies recurring payment patterns
func detectRecurringPayments(transactions []Transaction) []RecurringPayment {
	// Group transactions by merchant
	merchantTxns := make(map[string][]Transaction)

	for _, txn := range transactions {
		if txn.Amount < 0 {
			merchant := txn.Description
			merchantTxns[merchant] = append(merchantTxns[merchant], txn)
		}
	}

	var recurring []RecurringPayment

	for merchant, txns := range merchantTxns {
		if len(txns) < 2 {
			continue
		}

		// Sort by date
		sort.Slice(txns, func(i, j int) bool {
			return txns[i].Date.Before(txns[j].Date)
		})

		// Calculate intervals between payments
		var intervals []float64
		for i := 1; i < len(txns); i++ {
			days := txns[i].Date.Sub(txns[i-1].Date).Hours() / 24
			intervals = append(intervals, days)
		}

		// Calculate average interval
		var sumIntervals float64
		for _, interval := range intervals {
			sumIntervals += interval
		}
		avgInterval := sumIntervals / float64(len(intervals))

		// Calculate average amount
		var sumAmount float64
		for _, txn := range txns {
			sumAmount += math.Abs(txn.Amount)
		}
		avgAmount := sumAmount / float64(len(txns))

		// Determine if it's recurring (weekly: 5-9 days, monthly: 25-35 days)
		frequency := ""
		if avgInterval >= 5 && avgInterval <= 9 {
			frequency = "Weekly"
		} else if avgInterval >= 25 && avgInterval <= 35 {
			frequency = "Monthly"
		} else if avgInterval >= 85 && avgInterval <= 95 {
			frequency = "Quarterly"
		}

		if frequency != "" {
			recurring = append(recurring, RecurringPayment{
				Merchant:    merchant,
				Frequency:   frequency,
				AvgAmount:   avgAmount,
				Count:       len(txns),
				LastPayment: txns[len(txns)-1].Date,
			})
		}
	}

	// Sort by average amount (highest first)
	sort.Slice(recurring, func(i, j int) bool {
		return recurring[i].AvgAmount > recurring[j].AvgAmount
	})

	return recurring
}

// detectAnomalies finds unusual transactions (significantly higher than average)
func detectAnomalies(transactions []Transaction) []Anomaly {
	var debitAmounts []float64
	for _, txn := range transactions {
		if txn.Amount < 0 {
			debitAmounts = append(debitAmounts, math.Abs(txn.Amount))
		}
	}

	if len(debitAmounts) == 0 {
		return nil
	}

	// Calculate average
	var sum float64
	for _, amt := range debitAmounts {
		sum += amt
	}
	avg := sum / float64(len(debitAmounts))

	// Calculate standard deviation
	var variance float64
	for _, amt := range debitAmounts {
		variance += math.Pow(amt-avg, 2)
	}
	stdDev := math.Sqrt(variance / float64(len(debitAmounts)))

	// Anomaly threshold: mean + 2*stddev
	threshold := avg + (2 * stdDev)

	var anomalies []Anomaly
	for _, txn := range transactions {
		if txn.Amount < 0 && math.Abs(txn.Amount) > threshold {
			anomalies = append(anomalies, Anomaly{
				Date:        txn.Date,
				Merchant:    txn.Description,
				Amount:      math.Abs(txn.Amount),
				Description: "Unusually large transaction",
			})
		}
	}

	// Sort by amount (largest first)
	sort.Slice(anomalies, func(i, j int) bool {
		return anomalies[i].Amount > anomalies[j].Amount
	})

	// Return top 10
	if len(anomalies) > 10 {
		anomalies = anomalies[:10]
	}

	return anomalies
}

// calculateStats computes overall financial statistics
func calculateStats(transactions []Transaction) FinancialStats {
	stats := FinancialStats{}

	var debitAmounts []float64
	dayCount := make(map[string]int)

	for _, txn := range transactions {
		if txn.Amount > 0 {
			// Only count as income if categorized as Income (not refunds/small receives)
			if txn.Category == "Income" {
				stats.TotalIncome += txn.Amount
			}
			// Refunds reduce expenses rather than count as income
		} else {
			amount := math.Abs(txn.Amount)
			stats.TotalExpenses += amount
			debitAmounts = append(debitAmounts, amount)

			// Track transactions per day
			day := txn.Date.Format("2006-01-02")
			dayCount[day]++
		}
		stats.TransactionCount++
	}

	stats.NetCashflow = stats.TotalIncome - stats.TotalExpenses

	if len(debitAmounts) > 0 {
		stats.AvgTransaction = stats.TotalExpenses / float64(len(debitAmounts))

		// Find largest and smallest
		sort.Float64s(debitAmounts)
		stats.SmallestExpense = debitAmounts[0]
		stats.LargestExpense = debitAmounts[len(debitAmounts)-1]
	}

	// Find most active day
	maxCount := 0
	for day, count := range dayCount {
		if count > maxCount {
			maxCount = count
			stats.MostActiveDay = day
		}
	}

	// Calculate average daily spending
	if len(transactions) > 0 {
		firstDate := transactions[0].Date
		lastDate := transactions[len(transactions)-1].Date
		totalDays := lastDate.Sub(firstDate).Hours()/24 + 1
		if totalDays > 0 {
			stats.AvgDailySpending = stats.TotalExpenses / totalDays
		}
	}

	return stats
}

// analyzeSpendingTrend determines if spending is increasing, decreasing, or stable
func analyzeSpendingTrend(monthlyData []MonthlyData) string {
	if len(monthlyData) < 2 {
		return "Insufficient data"
	}

	// Compare first half vs second half
	midpoint := len(monthlyData) / 2
	
	var firstHalfAvg, secondHalfAvg float64
	
	for i := 0; i < midpoint; i++ {
		firstHalfAvg += monthlyData[i].Expenses
	}
	firstHalfAvg /= float64(midpoint)
	
	for i := midpoint; i < len(monthlyData); i++ {
		secondHalfAvg += monthlyData[i].Expenses
	}
	secondHalfAvg /= float64(len(monthlyData) - midpoint)

	// 10% threshold
	threshold := firstHalfAvg * 0.1

	if secondHalfAvg > firstHalfAvg+threshold {
		return "Increasing"
	} else if secondHalfAvg < firstHalfAvg-threshold {
		return "Decreasing"
	}
	return "Stable"
}

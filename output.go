package main

import (
	"fmt"
	"strings"
)

// PrintInsights displays the financial insights in a formatted way
func PrintInsights(insights *FinancialInsights) {
	printHeader("📊 FINANCIAL OVERVIEW")
	printStats(insights.Stats)

	printHeader("💰 MONTHLY CASHFLOW TREND")
	printMonthlyTrend(insights.MonthlyTrend)

	printHeader("📂 SPENDING BY CATEGORY")
	printCategoryBreakdown(insights.CategoryBreakdown)

	printHeader("🏪 TOP MERCHANTS")
	printTopMerchants(insights.TopMerchants)

	printHeader("🔄 RECURRING PAYMENTS")
	printRecurringPayments(insights.RecurringPayments)

	printHeader("⚠️  UNUSUAL TRANSACTIONS")
	printAnomalies(insights.Anomalies)

	printHeader("📈 INSIGHTS & TRENDS")
	printTrends(insights)
}

func printHeader(title string) {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println(title)
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()
}

func printStats(stats FinancialStats) {
	fmt.Printf("Total Income:        ₹%.2f\n", stats.TotalIncome)
	fmt.Printf("Total Expenses:      ₹%.2f\n", stats.TotalExpenses)
	
	netColor := "✅"
	if stats.NetCashflow < 0 {
		netColor = "❌"
	}
	fmt.Printf("Net Cashflow:        %s ₹%.2f\n", netColor, stats.NetCashflow)
	
	fmt.Printf("Transaction Count:   %d\n", stats.TransactionCount)
	fmt.Printf("Average Transaction: ₹%.2f\n", stats.AvgTransaction)
	fmt.Printf("Largest Expense:     ₹%.2f\n", stats.LargestExpense)
	fmt.Printf("Smallest Expense:    ₹%.2f\n", stats.SmallestExpense)
	fmt.Printf("Avg Daily Spending:  ₹%.2f\n", stats.AvgDailySpending)
	if stats.MostActiveDay != "" {
		fmt.Printf("Most Active Day:     %s\n", stats.MostActiveDay)
	}
}

func printMonthlyTrend(monthlyData []MonthlyData) {
	if len(monthlyData) == 0 {
		fmt.Println("No monthly data available")
		return
	}

	fmt.Printf("%-10s %15s %15s %15s\n", "Month", "Income", "Expenses", "Net")
	fmt.Println(strings.Repeat("-", 60))

	for _, data := range monthlyData {
		netSymbol := "+"
		if data.Net < 0 {
			netSymbol = ""
		}
		fmt.Printf("%-10s %15.2f %15.2f %s%14.2f\n",
			data.Month, data.Income, data.Expenses, netSymbol, data.Net)
	}
}

func printCategoryBreakdown(categories []CategoryBreakdown) {
	if len(categories) == 0 {
		fmt.Println("No category data available")
		return
	}

	var total float64
	for _, cat := range categories {
		total += cat.Amount
	}

	fmt.Printf("%-25s %15s %10s %10s\n", "Category", "Amount", "Count", "% of Total")
	fmt.Println(strings.Repeat("-", 65))

	for _, cat := range categories {
		percentage := (cat.Amount / total) * 100
		fmt.Printf("%-25s ₹%13.2f %10d %9.1f%%\n",
			cat.Category, cat.Amount, cat.Count, percentage)
	}
	
	fmt.Println(strings.Repeat("-", 65))
	fmt.Printf("%-25s ₹%13.2f\n", "TOTAL", total)
}

func printTopMerchants(merchants []MerchantSpending) {
	if len(merchants) == 0 {
		fmt.Println("No merchant data available")
		return
	}

	fmt.Printf("%-40s %15s %10s\n", "Merchant", "Amount", "Count")
	fmt.Println(strings.Repeat("-", 70))

	for i, merchant := range merchants {
		if i >= 10 { // Show top 10
			break
		}
		fmt.Printf("%-40s ₹%13.2f %10d\n",
			truncate(merchant.Merchant, 40), merchant.Amount, merchant.Count)
	}
}

func printRecurringPayments(recurring []RecurringPayment) {
	if len(recurring) == 0 {
		fmt.Println("No recurring payments detected")
		return
	}

	fmt.Printf("%-30s %-10s %15s %8s %15s\n",
		"Merchant", "Frequency", "Avg Amount", "Count", "Last Payment")
	fmt.Println(strings.Repeat("-", 85))

	for _, payment := range recurring {
		fmt.Printf("%-30s %-10s ₹%13.2f %8d %15s\n",
			truncate(payment.Merchant, 30),
			payment.Frequency,
			payment.AvgAmount,
			payment.Count,
			payment.LastPayment.Format("02-Jan-2006"))
	}
}

func printAnomalies(anomalies []Anomaly) {
	if len(anomalies) == 0 {
		fmt.Println("No unusual transactions detected")
		return
	}

	fmt.Printf("%-15s %-40s %15s\n", "Date", "Merchant", "Amount")
	fmt.Println(strings.Repeat("-", 75))

	for i, anomaly := range anomalies {
		if i >= 10 { // Show top 10
			break
		}
		fmt.Printf("%-15s %-40s ₹%13.2f\n",
			anomaly.Date.Format("02-Jan-2006"),
			truncate(anomaly.Merchant, 40),
			anomaly.Amount)
	}
}

func printTrends(insights *FinancialInsights) {
	fmt.Printf("Spending Trend:      %s\n", insights.SpendingTrend)
	
	if insights.Stats.TotalIncome > 0 {
		fmt.Printf("Savings Rate:        %.2f%%\n", insights.SavingsRate)
		
		if insights.SavingsRate > 20 {
			fmt.Println("💚 Great savings rate! Keep it up!")
		} else if insights.SavingsRate > 0 {
			fmt.Println("💛 Consider increasing your savings rate")
		} else {
			fmt.Println("❤️  Warning: Spending more than income")
		}
	}

	// Top spending category
	if len(insights.CategoryBreakdown) > 0 {
		topCategory := insights.CategoryBreakdown[0]
		fmt.Printf("\nTop Spending Category: %s (₹%.2f)\n",
			topCategory.Category, topCategory.Amount)
	}

	// Recurring payment total
	var recurringTotal float64
	for _, r := range insights.RecurringPayments {
		recurringTotal += r.AvgAmount
	}
	if recurringTotal > 0 {
		fmt.Printf("Monthly Recurring:     ₹%.2f\n", recurringTotal)
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

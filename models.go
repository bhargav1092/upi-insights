package main

import "time"

// Transaction represents a single UPI transaction
type Transaction struct {
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	Type        string    `json:"type"` // "credit" or "debit"
	Category    string    `json:"category"`
}

// MonthlyData represents cashflow data for a specific month
type MonthlyData struct {
	Month    string  `json:"month"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
	Net      float64 `json:"net"`
}

// CategoryBreakdown represents spending by category
type CategoryBreakdown struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Count    int     `json:"count"`
}

// MerchantSpending represents total spending with a merchant
type MerchantSpending struct {
	Merchant string  `json:"merchant"`
	Amount   float64 `json:"amount"`
	Count    int     `json:"count"`
}

// RecurringPayment represents detected recurring payments
type RecurringPayment struct {
	Merchant    string    `json:"merchant"`
	Frequency   string    `json:"frequency"` // "Weekly", "Monthly"
	AvgAmount   float64   `json:"avg_amount"`
	Count       int       `json:"count"`
	LastPayment time.Time `json:"last_payment"`
}

// Anomaly represents an unusual transaction
type Anomaly struct {
	Date        time.Time `json:"date"`
	Merchant    string    `json:"merchant"`
	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
}

// FinancialStats represents overall financial statistics
type FinancialStats struct {
	TotalIncome       float64 `json:"total_income"`
	TotalExpenses     float64 `json:"total_expenses"`
	NetCashflow       float64 `json:"net_cashflow"`
	AvgTransaction    float64 `json:"avg_transaction"`
	TransactionCount  int     `json:"transaction_count"`
	LargestExpense    float64 `json:"largest_expense"`
	SmallestExpense   float64 `json:"smallest_expense"`
	MostActiveDay     string  `json:"most_active_day"`
	AvgDailySpending  float64 `json:"avg_daily_spending"`
}

// FinancialInsights contains all analyzed insights
type FinancialInsights struct {
	Transactions       []Transaction        `json:"transactions"`
	MonthlyTrend       []MonthlyData        `json:"monthly_trend"`
	CategoryBreakdown  []CategoryBreakdown  `json:"category_breakdown"`
	TopMerchants       []MerchantSpending   `json:"top_merchants"`
	RecurringPayments  []RecurringPayment   `json:"recurring_payments"`
	Anomalies          []Anomaly            `json:"anomalies"`
	Stats              FinancialStats       `json:"stats"`
	SpendingTrend      string               `json:"spending_trend"` // "increasing", "decreasing", "stable"
	SavingsRate        float64              `json:"savings_rate"`
}

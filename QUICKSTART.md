# Quick Start Guide - UPI Financial Insights

## 🎯 What You've Got

A complete Go application that analyzes UPI transaction PDFs and generates comprehensive financial insights!

## 📦 Package Contents

```
upi-insights/
├── main.go              # Entry point - orchestrates the analysis
├── models.go            # Data structures for transactions and insights
├── pdf_parser.go        # Extracts and parses transactions from PDFs
├── analyzer.go          # Core analysis engine (trends, patterns, anomalies)
├── output.go            # Beautiful console output formatting
├── html_generator.go    # Creates interactive HTML dashboards
├── sample_data.go       # Test data generator
├── go.mod              # Go dependencies
├── run.sh              # Convenient run script
└── README.md           # Full documentation
```

## 🚀 Getting Started

### Option 1: Run with Your PDF
```bash
cd upi-insights
go run . your_statement.pdf
```

### Option 2: Test with Sample Data
```bash
cd upi-insights
go run . --sample
```

This generates 6 months of realistic transaction data and analyzes it!

## 📊 What You'll Get

### 1. Console Output
Beautiful formatted output showing:
- Total income, expenses, net cashflow
- Monthly trends
- Category breakdown with percentages
- Top merchants
- Recurring payments detected
- Unusual transactions flagged
- Key insights and savings rate

### 2. JSON Report (`financial_insights.json`)
Complete data export for:
- Integration with other tools
- Further analysis in Python/R
- Building custom reports
- Historical tracking

### 3. HTML Dashboard (`dashboard.html`)
Interactive web dashboard with:
- Line charts for monthly trends
- Pie charts for category breakdown
- Bar charts for top merchants
- Tables for recurring payments
- Anomaly highlights

## 🎨 Features Highlights

### Smart Categorization
Automatically categorizes transactions into:
- 🍔 Food & Dining (Zomato, Swiggy, restaurants)
- 🚗 Transportation (Uber, Ola, Metro, fuel)
- 🛍️ Shopping (Amazon, Flipkart, Myntra)
- 📺 Subscriptions (Netflix, Spotify, Prime)
- 💡 Bills & Utilities (electricity, rent, mobile)
- 🏥 Healthcare (pharmacy, hospital, doctor)
- 🎬 Entertainment (movies, games)
- 📚 Education (courses, books)
- 💰 Income (salary, refunds)
- 📦 Others (uncategorized)

### Recurring Payment Detection
Identifies patterns:
- ⏰ **Weekly**: 5-9 day intervals
- 📅 **Monthly**: 25-35 day intervals  
- 📆 **Quarterly**: 85-95 day intervals

Helps you spot unnecessary subscriptions!

### Anomaly Detection
Uses statistical analysis to flag:
- Unusually large transactions
- Potential fraud indicators
- One-time big expenses

Algorithm: Transactions > mean + 2*standard_deviation

### Spending Trends
Analyzes whether your spending is:
- 📈 Increasing (need to control)
- 📉 Decreasing (good job!)
- ➡️ Stable (predictable)

## 💡 Pro Tips

1. **Monthly Analysis**: Run this every month to track your financial health
2. **Budget Planning**: Use category breakdown to set realistic budgets
3. **Subscription Audit**: Check recurring payments for unused subscriptions
4. **Anomaly Review**: Investigate flagged transactions for accuracy
5. **Savings Goal**: Aim for 20%+ savings rate
6. **Share Insights**: Use HTML dashboard for family budget discussions

## 🛠️ Customization

### Add Your Own Categories
Edit `pdf_parser.go`:
```go
if containsAny(desc, []string{"gym", "fitness"}) {
    return "Fitness"
}
```

### Adjust Anomaly Sensitivity
Edit `analyzer.go`:
```go
// Less sensitive: change 2 to 3
threshold := avg + (3 * stdDev)
```

### Modify Recurring Detection
Edit `analyzer.go`:
```go
// Custom intervals
if avgInterval >= 13 && avgInterval <= 15 {
    frequency = "Biweekly"
}
```

## 📝 PDF Format Requirements

Your PDF should contain:
- ✅ Transaction dates (various formats supported)
- ✅ Amounts with ₹ or Rs. prefix
- ✅ Merchant/payee names or descriptions

Works with:
- Bank UPI statements (HDFC, ICICI, SBI, etc.)
- Payment apps (GPay, PhonePe, Paytm)
- Digital wallet statements

## 🎓 Understanding the Output

### Console Sections:

**📊 Financial Overview**
- Quick snapshot of your financial health
- Key metrics at a glance

**💰 Monthly Cashflow Trend**
- Income and expenses per month
- Net savings/deficit
- Trend analysis

**📂 Spending by Category**
- Where your money actually goes
- Percentage breakdown
- Transaction counts

**🏪 Top Merchants**
- Your biggest expense sources
- Helps identify spending patterns

**🔄 Recurring Payments**
- Subscriptions and regular bills
- Average amounts and frequencies
- Last payment dates

**⚠️ Unusual Transactions**
- Statistically significant large expenses
- Worth reviewing for accuracy

**📈 Insights & Trends**
- High-level summary
- Spending direction
- Savings rate analysis

## 🔐 Privacy & Security

- All processing is local on your machine
- No data sent to external servers
- PDF stays on your computer
- You control all generated files

## 🐛 Common Issues

**"Few transactions extracted"**
- PDF might be image-based (needs OCR)
- Try with a different bank's statement
- Check if PDF has selectable text

**"Incorrect categories"**
- Categories based on merchant name patterns
- Customize the rules in `pdf_parser.go`
- Add your specific merchant patterns

**"No recurring payments detected"**
- Need at least 2 months of data
- Payments must be reasonably regular
- Adjust interval thresholds if needed

## 🎯 Use Cases

### Personal Finance
- Track monthly spending habits
- Identify areas to cut costs
- Plan budgets based on real data
- Monitor savings progress

### Startup CEO (You!)
- Analyze business expenses
- Track vendor payments
- Identify recurring costs
- Optimize spending patterns

### Family Budgeting
- Shared expense tracking
- Category-wise allocation
- Savings goal monitoring
- Financial health discussions

## 🚀 Next Steps

1. Run with your actual PDF statement
2. Review the generated insights
3. Open the HTML dashboard in a browser
4. Identify one area to optimize spending
5. Run monthly to track progress

## 💬 Example Workflow

```bash
# Navigate to directory
cd upi-insights

# Test with sample data first
go run . --sample

# Review outputs
cat sample_insights.json
open sample_dashboard.html  # macOS
# or
xdg-open sample_dashboard.html  # Linux

# Run with your PDF
go run . ~/Downloads/upi_statement_jan2025.pdf

# Review your actual insights
open dashboard.html
```

## 🎉 You're All Set!

You now have a powerful financial analysis tool that can:
- Save you money by identifying wasteful spending
- Help plan budgets based on real patterns
- Track financial health over time
- Make data-driven financial decisions

Happy analyzing! 📊💰

---

**Built for:** Startup CEOs who want data-driven financial insights
**Language:** Go (fast, efficient, concurrent)
**Output:** Console, JSON, HTML dashboard
**Privacy:** 100% local processing

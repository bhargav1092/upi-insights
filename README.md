# UPI Financial Insights Analyzer

A comprehensive Go application that extracts transaction data from UPI PDF statements and generates detailed financial insights.

## 🚀 Features

### Core Analysis
- **PDF Parsing**: Automatically extracts transaction data from UPI statement PDFs
- **Web Upload Server**: Beautiful drag & drop interface for uploading PDFs (up to 500MB)
- **Smart Categorization**: Auto-categorizes transactions into 9+ categories (Food, Transport, Shopping, etc.)
- **Monthly Trends**: Track income, expenses, and net cashflow month-by-month
- **Category Breakdown**: See where your money goes by category
- **Top Merchants**: Identify your highest spending merchants

### Advanced Insights
- **Recurring Payment Detection**: Automatically detects weekly, monthly, and quarterly subscriptions
- **Anomaly Detection**: Flags unusual large transactions using statistical analysis
- **Spending Trends**: Identifies if your spending is increasing, decreasing, or stable
- **Savings Rate**: Calculates your savings rate as a percentage of income
- **Daily Analytics**: Average daily spending and most active transaction days

### Output Formats
- **Console Output**: Detailed formatted reports in your terminal
- **JSON Export**: Machine-readable data for further analysis
- **HTML Dashboard**: Beautiful interactive dashboard with charts

## 📋 Prerequisites

- Go 1.21 or higher
- A UPI transaction PDF statement

## 🚀 Quick Deploy to Railway (Share with Others)

**Deploy in 5 minutes:**

```bash
# 1. Install Railway CLI
npm install -g @railway/cli

# 2. Run deployment script
cd upi-insights
./deploy-railway.sh

# 3. Access your live URL
railway open
```

**You get a URL like:** `https://upi-insights-production.up.railway.app`

**Share with team:** Just send them the URL + credentials!

📚 **Detailed guides:**
- [Quick Deploy Guide](DEPLOY_NOW.md)
- [Deployment Walkthrough](DEPLOYMENT_WALKTHROUGH.md)
- [Pre-deployment Checklist](CHECKLIST.md)

---

## 🔧 Local Installation

1. Clone or download the project:
```bash
cd upi-insights
```

2. Install dependencies:
```bash
go mod download
```

## 💻 Usage

### Method 1: Command Line (Quick Analysis)
```bash
go run . your_statement.pdf
```

### Method 2: Web Upload Server (Recommended)
```bash
# Start the upload server
go run . --server

# Then open http://localhost:8080 in your browser
# Drag & drop your PDF (up to 500MB)
# Get instant analysis with interactive dashboard
```

### Method 3: Test with Sample Data
```bash
go run . --sample
```

### Expected PDF Format
The analyzer works with most UPI statement PDFs that contain:
- Transaction dates (various formats supported)
- Transaction amounts (with ₹ or Rs. prefix)
- Merchant/payee descriptions

Common formats supported:
- Bank UPI statements (HDFC, ICICI, SBI, etc.)
- Payment app statements (GPay, PhonePe, Paytm)
- Digital wallet statements

### Output Files
The program generates:
1. **Console Output**: Detailed analysis printed to terminal
2. **financial_insights.json**: Complete data in JSON format
3. **dashboard.html**: Interactive HTML dashboard (open in browser)

## 📊 Example Output

### Console Output
```
======================================================================
📊 FINANCIAL OVERVIEW
======================================================================

Total Income:        ₹150000.00
Total Expenses:      ₹98500.00
Net Cashflow:        ✅ ₹51500.00
Transaction Count:   247
Average Transaction: ₹398.79
Largest Expense:     ₹15000.00
Smallest Expense:    ₹10.00
Avg Daily Spending:  ₹3283.33

======================================================================
💰 MONTHLY CASHFLOW TREND
======================================================================

Month      Income        Expenses            Net
------------------------------------------------------------
2024-10      50000.00      32000.00     +18000.00
2024-11      50000.00      35500.00     +14500.00
2024-12      50000.00      31000.00     +19000.00
```

### Dashboard Preview
The HTML dashboard includes:
- Interactive line charts for monthly trends
- Pie charts for category breakdown
- Bar charts for top merchants
- Tables for recurring payments and anomalies
- Key insights and statistics

## 🎯 Categories

Transactions are automatically categorized into:
- **Food & Dining**: Restaurants, food delivery (Zomato, Swiggy)
- **Transportation**: Uber, Ola, Metro, fuel
- **Shopping**: Amazon, Flipkart, Myntra
- **Subscriptions**: Netflix, Spotify, Prime
- **Bills & Utilities**: Electricity, water, rent, mobile recharge
- **Healthcare**: Pharmacy, hospital, doctor
- **Entertainment**: Movies, games
- **Education**: Courses, books
- **Income**: Salary, refunds, transfers
- **Others**: Uncategorized transactions

## 🔍 Recurring Payment Detection

The analyzer identifies recurring payments by:
- Detecting same merchants across multiple months
- Calculating average payment intervals
- Classifying as Weekly (5-9 days), Monthly (25-35 days), or Quarterly (85-95 days)
- Computing average payment amounts

## ⚠️ Anomaly Detection

Unusual transactions are detected using statistical analysis:
- Calculates mean and standard deviation of all transactions
- Flags transactions > mean + 2*stddev
- Helps identify large one-time expenses

## 🛠️ Customization

### Adding New Categories
Edit `pdf_parser.go` in the `categorizeTransaction` function:

```go
if containsAny(desc, []string{"gym", "fitness", "yoga"}) {
    return "Fitness"
}
```

### Adjusting Anomaly Threshold
Edit `analyzer.go` in the `detectAnomalies` function:

```go
// Change from 2 to 3 for less sensitive detection
threshold := avg + (3 * stdDev)
```

### Custom Date Formats
Add more date formats in `pdf_parser.go`:

```go
formats := []string{
    "02-01-2006",
    "YOUR_FORMAT_HERE",
}
```

## 📁 Project Structure

```
upi-insights/
├── main.go              # Entry point with CLI + server modes
├── models.go            # Data structures
├── pdf_parser.go        # PDF extraction & parsing
├── analyzer.go          # Financial analysis logic
├── output.go            # Console output formatting
├── html_generator.go    # HTML dashboard generation
├── upload_server.go     # Web upload server with drag & drop UI
├── sample_data.go       # Test data generator
├── go.mod              # Go module file
├── README.md           # This file
├── QUICKSTART.md       # Quick start guide
└── UPLOAD_GUIDE.md     # Detailed upload documentation
```

## 🐛 Troubleshooting

### PDF Not Parsing
- Ensure the PDF is not password-protected
- Check if the PDF contains text (not just images)
- Try with a different statement format

### Few Transactions Extracted
- The parser tries multiple formats automatically
- Check the PDF text extraction quality
- Some scanned PDFs may require OCR preprocessing

### Incorrect Categorization
- Categories are based on merchant name patterns
- You can customize the categorization rules in `pdf_parser.go`

## 📝 License

This project is provided as-is for educational and personal use.

## 🤝 Contributing

Feel free to fork and customize for your needs!

## 💡 Tips

1. Run the analyzer monthly to track spending trends
2. Use the HTML dashboard to share insights with family
3. Export JSON for integration with other tools
4. Check recurring payments to identify unnecessary subscriptions
5. Monitor anomalies for potential fraud or unusual activity

## 🔮 Future Enhancements

Potential features for future versions:
- Multi-PDF processing
- Budget tracking and alerts
- Predictive spending forecasts
- Export to Excel
- Database storage for historical analysis
- Mobile app integration
- Email report generation
# upi-insights

package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"
)

func GenerateHTMLDashboard(insights *FinancialInsights, outputPath string) error {
	html := buildDashboard(insights)
	return os.WriteFile(outputPath, []byte(html), 0644)
}

func buildDashboard(ins *FinancialInsights) string {
	nextMonthPrediction := predictNextMonth(ins)
	savingsOpportunities := findSavingsOpportunities(ins)
	budgetWarnings := findBudgetWarnings(ins)

	catLabels := "["
	catData := "["
	catColors := `["#f97316","#8b5cf6","#06b6d4","#10b981","#f59e0b","#ef4444","#3b82f6","#ec4899"]`
	for i, c := range ins.CategoryBreakdown {
		if i >= 8 { break }
		if i > 0 { catLabels += ","; catData += "," }
		catLabels += fmt.Sprintf(`"%s"`, c.Category)
		catData += fmt.Sprintf("%.0f", c.Amount)
	}
	catLabels += "]"; catData += "]"

	monthLabels := "["; monthIncome := "["; monthExpenses := "["
	for i, m := range ins.MonthlyTrend {
		if i > 0 { monthLabels += ","; monthIncome += ","; monthExpenses += "," }
		monthLabels += fmt.Sprintf(`"%s"`, m.Month)
		monthIncome += fmt.Sprintf("%.0f", m.Income)
		monthExpenses += fmt.Sprintf("%.0f", math.Abs(m.Expenses))
	}
	monthLabels += "]"; monthIncome += "]"; monthExpenses += "]"

	merchantsHTML := ""
	for i, m := range ins.TopMerchants {
		if i >= 8 { break }
		pct := 0.0
		if ins.Stats.TotalExpenses != 0 {
			pct = (m.Amount / math.Abs(ins.Stats.TotalExpenses)) * 100
		}
		emoji := merchantEmoji(m.Merchant)
		merchantsHTML += fmt.Sprintf(`<div class="merchant-row">
			<div class="merchant-info"><span class="merchant-icon">%s</span>
			<div><div class="merchant-name">%s</div><div class="merchant-count">%d transactions</div></div></div>
			<div class="merchant-right"><div class="merchant-amount">₹%.0f</div>
			<div class="merchant-bar-wrap"><div class="merchant-bar" style="width:%.0f%%"></div></div></div>
		</div>`, emoji, truncate(m.Merchant, 22), m.Count, m.Amount, pct)
	}

	recurringHTML := ""
	for _, r := range ins.RecurringPayments {
		nextDate := r.LastPayment.AddDate(0, 1, 0)
		daysUntil := int(time.Until(nextDate).Hours() / 24)
		urgency := "upcoming"
		if daysUntil <= 3 { urgency = "urgent" } else if daysUntil <= 7 { urgency = "soon" }
		recurringHTML += fmt.Sprintf(`<div class="recurring-item %s">
			<div><div class="recurring-name">%s</div><div class="recurring-freq">%s · %d payments</div></div>
			<div style="text-align:right"><div class="recurring-amount">₹%.0f</div><div class="recurring-due">Due ~%d days</div></div>
		</div>`, urgency, truncate(r.Merchant, 20), r.Frequency, r.Count, r.AvgAmount, daysUntil)
	}
	if recurringHTML == "" { recurringHTML = `<div class="empty-state">No recurring payments detected</div>` }

	anomaliesHTML := ""
	for i, a := range ins.Anomalies {
		if i >= 5 { break }
		anomaliesHTML += fmt.Sprintf(`<div class="anomaly-item">
			<div class="anomaly-icon">⚠️</div>
			<div><div class="anomaly-merchant">%s</div><div class="anomaly-date">%s</div></div>
			<div class="anomaly-amount">₹%.0f</div>
		</div>`, truncate(a.Merchant, 20), a.Date.Format("02 Jan"), a.Amount)
	}
	if anomaliesHTML == "" { anomaliesHTML = `<div class="empty-state">✅ No unusual transactions detected</div>` }

	savingsHTML := ""
	for _, s := range savingsOpportunities {
		savingsHTML += fmt.Sprintf(`<div class="savings-item">
			<div class="savings-icon">💡</div>
			<div class="savings-text">%s</div>
			<div class="savings-amount">Save ₹%.0f</div>
		</div>`, s.tip, s.amount)
	}
	if savingsHTML == "" { savingsHTML = `<div class="empty-state">Keep it up! Spending looks healthy.</div>` }

	warningsHTML := ""
	for _, w := range budgetWarnings {
		warningsHTML += fmt.Sprintf(`<div class="warning-item">
			<span class="warning-badge">%s</span><span class="warning-text">%s</span>
		</div>`, w.level, w.msg)
	}
	if warningsHTML == "" { warningsHTML = `<div class="empty-state">✅ No budget concerns</div>` }

	trendIcon := "→"; trendClass := "stable"
	if ins.SpendingTrend == "Increasing" { trendIcon = "↑"; trendClass = "bad" } else if ins.SpendingTrend == "Decreasing" { trendIcon = "↓"; trendClass = "good" }

	savingsRateClass := "bad"
	if ins.SavingsRate >= 20 { savingsRateClass = "good" } else if ins.SavingsRate >= 10 { savingsRateClass = "ok" }

	dateRange := ""
	if len(ins.Transactions) > 0 {
		sorted := make([]Transaction, len(ins.Transactions))
		copy(sorted, ins.Transactions)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Date.Before(sorted[j].Date) })
		dateRange = fmt.Sprintf("%s – %s", sorted[0].Date.Format("2 Jan 2006"), sorted[len(sorted)-1].Date.Format("2 Jan 2006"))
	}


	// Pre-format all values as strings to avoid type mismatches
	totalSpent    := fmt.Sprintf("%.0f", math.Abs(ins.Stats.TotalExpenses))
	totalReceived := fmt.Sprintf("%.0f", ins.Stats.TotalIncome)
	netCashflow   := fmt.Sprintf("%.0f", ins.Stats.NetCashflow)
	avgDaily      := fmt.Sprintf("%.0f", ins.Stats.AvgDailySpending)
	savingsRate   := fmt.Sprintf("%.1f", ins.SavingsRate)
	numCategories := fmt.Sprintf("%d", len(ins.CategoryBreakdown))
	numIncome     := fmt.Sprintf("%d", countIncomeTransactions(ins.Transactions))
	numRecurring  := fmt.Sprintf("%d", len(ins.RecurringPayments))
	numMonths     := fmt.Sprintf("%d", len(ins.MonthlyTrend))
	numTxns       := fmt.Sprintf("%d", ins.Stats.TransactionCount)
	predAmount    := fmt.Sprintf("%.0f", nextMonthPrediction.amount)
	generatedDate := time.Now().Format("2 Jan 2006")

	html := `<!DOCTYPE html>
<html lang="en"><head>
<meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1.0">
<title>UPI Financial Insights</title>
<link href="https://fonts.googleapis.com/css2?family=Syne:wght@400;600;700;800&family=DM+Mono:wght@400;500&family=DM+Sans:wght@300;400;500&display=swap" rel="stylesheet">
<script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.0/dist/chart.umd.min.js"></script>
` + dashboardCSS() + `
</head><body>
<div class="noise"></div><div class="glow"></div><div class="glow2"></div>
<div class="container">
<div class="header">
  <div><h1>💳 UPI Insights</h1><div class="subtitle">` + dateRange + ` · ` + numTxns + ` transactions analyzed</div></div>
  <div style="display:flex;align-items:center;gap:10px;flex-wrap:wrap">
    <span class="trend-pill ` + trendClass + `">` + trendClass + ` Spending ` + trendIcon + `</span>
    <span class="header-badge">Generated ` + generatedDate + `</span>
  </div>
</div>
<div class="stats-grid">
  <div class="stat-card orange" style="animation-delay:0s">
    <div class="stat-label">Total Spent</div>
    <div class="stat-value">₹` + totalSpent + `</div>
    <div class="stat-sub">across ` + numCategories + ` categories</div>
  </div>
  <div class="stat-card purple" style="animation-delay:0.05s">
    <div class="stat-label">Total Received</div>
    <div class="stat-value">₹` + totalReceived + `</div>
    <div class="stat-sub">` + numIncome + ` income entries</div>
  </div>
  <div class="stat-card teal" style="animation-delay:0.1s">
    <div class="stat-label">Net Cashflow</div>
    <div class="stat-value ` + netClass(ins.Stats.NetCashflow) + `">₹` + netCashflow + `</div>
    <div class="stat-sub">avg ₹` + avgDaily + `/day spent</div>
  </div>
  <div class="stat-card green" style="animation-delay:0.15s">
    <div class="stat-label">Savings Rate</div>
    <div class="stat-value ` + savingsRateClass + `">` + savingsRate + `%</div>
    <div class="stat-sub">` + numRecurring + ` recurring detected</div>
  </div>
</div>
<div class="prediction-banner">
  <div class="prediction-icon">🔮</div>
  <div class="prediction-text"><h3>Next Month Prediction</h3><p>` + nextMonthPrediction.reason + `</p></div>
  <div class="prediction-amount">₹` + predAmount + `</div>
</div>
<div class="main-grid">
  <div class="card full-width" style="animation-delay:0.2s">
    <div class="card-header"><div class="card-title">📈 Monthly Cashflow Trend</div><span class="card-badge orange">Last ` + numMonths + ` months</span></div>
    <canvas id="trendChart"></canvas>
  </div>
  <div class="card" style="animation-delay:0.25s">
    <div class="card-header"><div class="card-title">🗂️ Spending by Category</div><span class="card-badge purple">Breakdown</span></div>
    <canvas id="catChart"></canvas>
  </div>
  <div class="card" style="animation-delay:0.3s">
    <div class="card-header"><div class="card-title">🏪 Top Merchants</div><span class="card-badge orange">By spend</span></div>
    ` + merchantsHTML + `
  </div>
  <div class="card" style="animation-delay:0.35s">
    <div class="card-header"><div class="card-title">🔄 Recurring Payments</div><span class="card-badge teal">Upcoming</span></div>
    ` + recurringHTML + `
  </div>
  <div class="card" style="animation-delay:0.4s">
    <div class="card-header"><div class="card-title">⚠️ Unusual Transactions</div><span class="card-badge purple">Anomalies</span></div>
    ` + anomaliesHTML + `
  </div>
  <div class="card" style="animation-delay:0.45s">
    <div class="card-header"><div class="card-title">💡 Savings Opportunities</div><span class="card-badge orange">AI Suggestions</span></div>
    ` + savingsHTML + `
  </div>
  <div class="card full-width" style="animation-delay:0.5s">
    <div class="card-header"><div class="card-title">🚨 Budget Warnings</div><span class="card-badge purple">Alerts</span></div>
    ` + warningsHTML + `
  </div>
  <div class="card full-width" style="animation-delay:0.55s">
    <div class="card-header"><div class="card-title">📋 Recent Transactions</div><span class="card-badge teal">Latest 20</span></div>
    <div style="overflow-x:auto"><table class="txn-table">
      <thead><tr><th>Date</th><th>Description</th><th>Category</th><th>Type</th><th style="text-align:right">Amount</th></tr></thead>
      <tbody>` + buildTransactionsTable(ins.Transactions) + `</tbody>
    </table></div>
  </div>
</div>
</div>
<script>
Chart.defaults.color='#6b6b80';
Chart.defaults.borderColor='rgba(255,255,255,0.07)';
new Chart(document.getElementById('trendChart'),{type:'bar',data:{labels:` + monthLabels + `,datasets:[{label:'Income',data:` + monthIncome + `,backgroundColor:'rgba(16,185,129,0.7)',borderRadius:6,borderSkipped:false},{label:'Expenses',data:` + monthExpenses + `,backgroundColor:'rgba(249,115,22,0.7)',borderRadius:6,borderSkipped:false}]},options:{responsive:true,plugins:{legend:{position:'top'}},scales:{x:{grid:{display:false}},y:{grid:{color:'rgba(255,255,255,0.04)'},ticks:{callback:v=>'₹'+(v>=1000?(v/1000).toFixed(0)+'k':v)}}}}});
new Chart(document.getElementById('catChart'),{type:'doughnut',data:{labels:` + catLabels + `,datasets:[{data:` + catData + `,backgroundColor:` + catColors + `,borderWidth:2,borderColor:'#13131a',hoverOffset:8}]},options:{responsive:true,cutout:'65%',plugins:{legend:{position:'right',labels:{boxWidth:12,padding:12}},tooltip:{callbacks:{label:ctx=>' ₹'+ctx.parsed.toLocaleString('en-IN')}}}}});
</script></body></html>`
	return html
}

func buildTransactionsTable(txns []Transaction) string {
	var sb strings.Builder
	sorted := make([]Transaction, len(txns))
	copy(sorted, txns)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Date.After(sorted[j].Date) })
	limit := 20
	if len(sorted) < limit { limit = len(sorted) }
	for i := 0; i < limit; i++ {
		t := sorted[i]
		amtClass, amtPrefix := "txn-debit", "-"
		if t.Amount > 0 { amtClass = "txn-credit"; amtPrefix = "+" }
		sb.WriteString(`<tr>`)
		sb.WriteString(`<td style="color:var(--muted);font-family:'DM Mono',monospace;font-size:0.78rem">` + t.Date.Format("02 Jan") + `</td>`)
		sb.WriteString(`<td>` + truncate(t.Description, 28) + `</td>`)
		sb.WriteString(`<td><span class="txn-cat">` + t.Category + `</span></td>`)
		sb.WriteString(`<td style="color:var(--muted);font-size:0.78rem">` + t.Type + `</td>`)
		sb.WriteString(`<td class="` + amtClass + `" style="text-align:right">` + amtPrefix + `₹` + fmt.Sprintf("%.0f", math.Abs(t.Amount)) + `</td>`)
		sb.WriteString(`</tr>`)
	}
	return sb.String()
}

func countIncomeTransactions(txns []Transaction) int {
	c := 0
	for _, t := range txns { if t.Amount > 0 { c++ } }
	return c
}

func netClass(net float64) string {
	if net >= 0 { return "good" }
	return "bad"
}

func merchantEmoji(name string) string {
	lower := strings.ToLower(name)
	if strings.Contains(lower, "swiggy") || strings.Contains(lower, "zomato") { return "🍔" }
	if strings.Contains(lower, "blinkit") || strings.Contains(lower, "grofer") { return "🛒" }
	if strings.Contains(lower, "amazon") { return "📦" }
	if strings.Contains(lower, "uber") || strings.Contains(lower, "ola") { return "🚗" }
	if strings.Contains(lower, "netflix") || strings.Contains(lower, "prime") || strings.Contains(lower, "spotify") { return "📺" }
	if strings.Contains(lower, "cred") { return "💳" }
	if strings.Contains(lower, "poptech") { return "🏢" }
	if strings.Contains(lower, "health") || strings.Contains(lower, "orange") { return "🏥" }
	if strings.Contains(lower, "rent") { return "🏠" }
	return "💸"
}

// ── Types ──────────────────────────────────────────────────────────────────

type prediction struct {
	amount float64
	reason string
}

type savingsTip struct {
	tip    string
	amount float64
}

type budgetWarning struct {
	level string
	msg   string
}

// ── Prediction ─────────────────────────────────────────────────────────────

func predictNextMonth(ins *FinancialInsights) prediction {
	if len(ins.MonthlyTrend) == 0 {
		return prediction{ins.Stats.AvgDailySpending * 30, "Based on daily average spending"}
	}
	n := len(ins.MonthlyTrend)
	var sum float64
	count := 0
	for i := n - 1; i >= 0 && count < 3; i-- {
		sum += math.Abs(ins.MonthlyTrend[i].Expenses)
		count++
	}
	avg := sum / float64(count)
	reason := "Based on last 3 months average"
	if ins.SpendingTrend == "Increasing" {
		avg *= 1.1
		reason = "Trending up — expect ~10% more next month"
	} else if ins.SpendingTrend == "Decreasing" {
		avg *= 0.92
		reason = "Trending down — on track to spend less"
	}
	return prediction{avg, reason}
}

// ── Savings Opportunities ──────────────────────────────────────────────────

func findSavingsOpportunities(ins *FinancialInsights) []savingsTip {
	var tips []savingsTip
	for _, c := range ins.CategoryBreakdown {
		switch c.Category {
		case "Food & Dining":
			if c.Amount > 5000 {
				tips = append(tips, savingsTip{"Reduce food delivery by 20% — cook more", c.Amount * 0.2})
			}
		case "Subscriptions":
			if c.Amount > 2000 {
				tips = append(tips, savingsTip{"Audit and cancel unused subscriptions", c.Amount * 0.3})
			}
		case "Transportation":
			if c.Amount > 3000 {
				tips = append(tips, savingsTip{"Consolidate rides and use public transport", c.Amount * 0.15})
			}
		case "Others":
			if c.Amount > 10000 {
				tips = append(tips, savingsTip{"Large uncategorized spend — review transactions", c.Amount * 0.1})
			}
		}
	}
	return tips
}

// ── Budget Warnings ────────────────────────────────────────────────────────

func findBudgetWarnings(ins *FinancialInsights) []budgetWarning {
	var warnings []budgetWarning
	for _, c := range ins.CategoryBreakdown {
		pct := 0.0
		if ins.Stats.TotalExpenses != 0 {
			pct = (c.Amount / math.Abs(ins.Stats.TotalExpenses)) * 100
		}
		if pct > 40 {
			warnings = append(warnings, budgetWarning{"HIGH", c.Category + " is " + fmt.Sprintf("%.0f", pct) + "% of spending — ₹" + fmt.Sprintf("%.0f", c.Amount)})
		} else if pct > 25 {
			warnings = append(warnings, budgetWarning{"WATCH", c.Category + " is " + fmt.Sprintf("%.0f", pct) + "% of spending — ₹" + fmt.Sprintf("%.0f", c.Amount)})
		}
	}
	if ins.SavingsRate < 10 {
		warnings = append(warnings, budgetWarning{"CRITICAL", "Savings rate " + fmt.Sprintf("%.1f", ins.SavingsRate) + "% is low — aim for 20%+"})
	}
	if ins.SpendingTrend == "Increasing" {
		warnings = append(warnings, budgetWarning{"WATCH", "Spending is trending upward month-over-month"})
	}
	if ins.Stats.LargestExpense > 50000 {
		warnings = append(warnings, budgetWarning{"INFO", "Largest expense was ₹" + fmt.Sprintf("%.0f", ins.Stats.LargestExpense) + " — verify this was intentional"})
	}
	return warnings
}

// ── CSS ────────────────────────────────────────────────────────────────────

func dashboardCSS() string {
	return `*,*::before,*::after{box-sizing:border-box;margin:0;padding:0}` +
		`:root{--bg:#0a0a0f;--surface:#13131a;--surface2:#1c1c26;--border:rgba(255,255,255,0.07);--text:#f0f0f5;--muted:#6b6b80;--accent:#f97316;--accent2:#8b5cf6;--accent3:#06b6d4;--good:#10b981;--bad:#ef4444;--warn:#f59e0b;--radius:16px}` +
		`body{font-family:'DM Sans',sans-serif;background:var(--bg);color:var(--text);min-height:100vh}` +
		`.glow{position:fixed;width:600px;height:600px;border-radius:50%;background:radial-gradient(circle,rgba(249,115,22,0.06) 0%,transparent 70%);top:-200px;right:-200px;pointer-events:none;z-index:0}` +
		`.glow2{position:fixed;width:400px;height:400px;border-radius:50%;background:radial-gradient(circle,rgba(139,92,246,0.05) 0%,transparent 70%);bottom:0;left:0;pointer-events:none;z-index:0}` +
		`.container{max-width:1280px;margin:0 auto;padding:40px 24px;position:relative;z-index:1}` +
		`.header{display:flex;justify-content:space-between;align-items:flex-start;margin-bottom:48px;padding-bottom:32px;border-bottom:1px solid var(--border)}` +
		`.header h1{font-family:'Syne',sans-serif;font-size:2rem;font-weight:800;letter-spacing:-0.02em;background:linear-gradient(135deg,#fff 0%,#f97316 100%);-webkit-background-clip:text;-webkit-text-fill-color:transparent}` +
		`.subtitle{color:var(--muted);font-size:0.85rem;margin-top:4px;font-family:'DM Mono',monospace}` +
		`.header-badge{background:var(--surface2);border:1px solid var(--border);border-radius:100px;padding:8px 16px;font-size:0.8rem;color:var(--muted);font-family:'DM Mono',monospace}` +
		`.stats-grid{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:32px}` +
		`.stat-card{background:var(--surface);border:1px solid var(--border);border-radius:var(--radius);padding:24px;position:relative;overflow:hidden;transition:transform 0.2s}` +
		`.stat-card:hover{transform:translateY(-2px);border-color:rgba(255,255,255,0.12)}` +
		`.stat-card::before{content:'';position:absolute;top:0;left:0;right:0;height:2px}` +
		`.stat-card.orange::before{background:linear-gradient(90deg,var(--accent),transparent)}` +
		`.stat-card.purple::before{background:linear-gradient(90deg,var(--accent2),transparent)}` +
		`.stat-card.teal::before{background:linear-gradient(90deg,var(--accent3),transparent)}` +
		`.stat-card.green::before{background:linear-gradient(90deg,var(--good),transparent)}` +
		`.stat-label{font-size:0.75rem;color:var(--muted);text-transform:uppercase;letter-spacing:0.08em;margin-bottom:12px;font-family:'DM Mono',monospace}` +
		`.stat-value{font-family:'Syne',sans-serif;font-size:1.75rem;font-weight:700;letter-spacing:-0.02em;line-height:1}` +
		`.stat-value.good{color:var(--good)}.stat-value.bad{color:var(--bad)}.stat-value.ok{color:var(--warn)}` +
		`.stat-sub{font-size:0.78rem;color:var(--muted);margin-top:8px}` +
		`.prediction-banner{background:linear-gradient(135deg,rgba(249,115,22,0.1) 0%,rgba(139,92,246,0.1) 100%);border:1px solid rgba(249,115,22,0.2);border-radius:var(--radius);padding:20px 28px;margin-bottom:32px;display:flex;align-items:center;gap:16px}` +
		`.prediction-icon{font-size:2rem}` +
		`.prediction-text h3{font-family:'Syne',sans-serif;font-size:1rem;font-weight:700;color:var(--accent)}` +
		`.prediction-text p{font-size:0.875rem;color:var(--muted);margin-top:2px}` +
		`.prediction-amount{margin-left:auto;font-family:'Syne',sans-serif;font-size:1.5rem;font-weight:800;color:var(--accent)}` +
		`.main-grid{display:grid;grid-template-columns:1fr 1fr;gap:20px;margin-bottom:20px}` +
		`.full-width{grid-column:1/-1}` +
		`.card{background:var(--surface);border:1px solid var(--border);border-radius:var(--radius);padding:24px}` +
		`.card-header{display:flex;justify-content:space-between;align-items:center;margin-bottom:20px}` +
		`.card-title{font-family:'Syne',sans-serif;font-size:0.95rem;font-weight:700}` +
		`.card-badge{font-size:0.72rem;padding:4px 10px;border-radius:100px;font-family:'DM Mono',monospace}` +
		`.card-badge.orange{background:rgba(249,115,22,0.15);color:var(--accent)}` +
		`.card-badge.purple{background:rgba(139,92,246,0.15);color:var(--accent2)}` +
		`.card-badge.teal{background:rgba(6,182,212,0.15);color:var(--accent3)}` +
		`.merchant-row{display:flex;align-items:center;justify-content:space-between;padding:10px 0;border-bottom:1px solid var(--border)}` +
		`.merchant-row:last-child{border-bottom:none}` +
		`.merchant-info{display:flex;align-items:center;gap:10px}` +
		`.merchant-icon{font-size:1.4rem;width:32px;text-align:center}` +
		`.merchant-name{font-size:0.875rem;font-weight:500}` +
		`.merchant-count{font-size:0.72rem;color:var(--muted)}` +
		`.merchant-right{text-align:right}` +
		`.merchant-amount{font-family:'DM Mono',monospace;font-size:0.9rem;font-weight:500;color:var(--accent)}` +
		`.merchant-bar-wrap{height:3px;width:80px;background:var(--surface2);border-radius:2px;margin-top:4px;margin-left:auto}` +
		`.merchant-bar{height:100%;background:var(--accent);border-radius:2px}` +
		`.recurring-item{display:flex;justify-content:space-between;padding:12px 14px;border-radius:10px;margin-bottom:8px;border:1px solid var(--border);background:var(--surface2)}` +
		`.recurring-item.urgent{border-color:rgba(239,68,68,0.3);background:rgba(239,68,68,0.05)}` +
		`.recurring-item.soon{border-color:rgba(245,158,11,0.3);background:rgba(245,158,11,0.05)}` +
		`.recurring-name{font-size:0.875rem;font-weight:500}` +
		`.recurring-freq{font-size:0.72rem;color:var(--muted);margin-top:2px}` +
		`.recurring-amount{font-family:'DM Mono',monospace;font-size:0.9rem;font-weight:500}` +
		`.recurring-due{font-size:0.72rem;color:var(--muted);margin-top:2px}` +
		`.anomaly-item{display:flex;align-items:center;gap:12px;padding:10px 0;border-bottom:1px solid var(--border)}` +
		`.anomaly-item:last-child{border-bottom:none}` +
		`.anomaly-merchant{font-size:0.875rem;font-weight:500}` +
		`.anomaly-date{font-size:0.72rem;color:var(--muted)}` +
		`.anomaly-amount{margin-left:auto;font-family:'DM Mono',monospace;font-size:0.9rem;color:var(--bad)}` +
		`.savings-item{display:flex;align-items:center;gap:10px;padding:12px 14px;background:rgba(16,185,129,0.05);border:1px solid rgba(16,185,129,0.15);border-radius:10px;margin-bottom:8px}` +
		`.savings-text{font-size:0.82rem;color:var(--muted);flex:1}` +
		`.savings-amount{font-family:'DM Mono',monospace;font-size:0.82rem;color:var(--good);white-space:nowrap}` +
		`.warning-item{display:flex;align-items:center;gap:10px;padding:10px 0;border-bottom:1px solid var(--border)}` +
		`.warning-item:last-child{border-bottom:none}` +
		`.warning-badge{font-size:0.68rem;font-weight:600;padding:3px 8px;border-radius:100px;text-transform:uppercase;background:rgba(245,158,11,0.15);color:var(--warn);font-family:'DM Mono',monospace;white-space:nowrap}` +
		`.warning-text{font-size:0.82rem;color:var(--muted)}` +
		`.trend-pill{display:inline-flex;align-items:center;gap:6px;padding:4px 12px;border-radius:100px;font-size:0.8rem;font-weight:600;font-family:'DM Mono',monospace}` +
		`.trend-pill.good{background:rgba(16,185,129,0.15);color:var(--good)}` +
		`.trend-pill.bad{background:rgba(239,68,68,0.15);color:var(--bad)}` +
		`.trend-pill.stable{background:rgba(107,107,128,0.15);color:var(--muted)}` +
		`canvas{max-height:260px}` +
		`.empty-state{color:var(--muted);font-size:0.82rem;padding:20px 0;text-align:center}` +
		`.txn-table{width:100%;border-collapse:collapse}` +
		`.txn-table th{font-size:0.7rem;text-transform:uppercase;letter-spacing:0.08em;color:var(--muted);padding:8px 12px;text-align:left;border-bottom:1px solid var(--border);font-family:'DM Mono',monospace}` +
		`.txn-table td{padding:10px 12px;font-size:0.82rem;border-bottom:1px solid rgba(255,255,255,0.04)}` +
		`.txn-table tr:last-child td{border-bottom:none}` +
		`.txn-table tr:hover td{background:var(--surface2)}` +
		`.txn-cat{font-size:0.68rem;padding:2px 8px;border-radius:100px;background:var(--surface2);color:var(--muted)}` +
		`.txn-debit{color:var(--bad);font-family:'DM Mono',monospace}` +
		`.txn-credit{color:var(--good);font-family:'DM Mono',monospace}` +
		`@media(max-width:900px){.stats-grid{grid-template-columns:repeat(2,1fr)}.main-grid{grid-template-columns:1fr}.full-width{grid-column:1}.header{flex-direction:column;gap:12px}}`
}

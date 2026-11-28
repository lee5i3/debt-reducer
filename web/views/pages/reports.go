package pages

import (
	"fmt"
	"strings"
	"time"

	"github.com/lee5i3/debt-reducer/internal/debt"
	"github.com/lee5i3/debt-reducer/internal/service"
	"github.com/lee5i3/debt-reducer/web/views/components"
)

// ReportData is a report page: the list of reports on the left and the
// open report.
type ReportData struct {
	Shell    components.Shell
	Plan     *service.TrackedPlan
	Report   *service.DebtReport
	AsOf     time.Time
	Strategy debt.Strategy
	Order    debt.Order
}

// reportLink is one entry in the list of reports.
type reportLink struct {
	Path, Title, About string
}

// reports lists every report, in the order shown on the left. Add new ones
// here with their own page under /reports.
var reports = []reportLink{
	{Path: "/reports/debts", Title: "Debt summary", About: "Every debt, its payoff and interest"},
}

// interestPct is a row's interest to come against the most of any row.
func interestPct(row service.DebtReportRow, most debt.Money) int {
	if most <= 0 {
		return 0
	}
	return int(row.InterestAhead * 100 / most)
}

// paymentsLeftText is e.g. "4 payments" for a row.
func paymentsLeftText(n int) string {
	if n == 1 {
		return "1 payment"
	}
	return fmt.Sprintf("%d payments", n)
}

// nextPaymentNote says what a row's next payment is made of.
func nextPaymentNote(row service.DebtReportRow) string {
	if row.NextExtra > 0 {
		return monthShort(row.NextMonth) + " · " + row.NextExtra.String() + " extra"
	}
	return monthShort(row.NextMonth) + " · minimum"
}

// extraFromText says when a debt starts getting more than its minimum.
func extraFromText(row service.DebtReportRow) (string, string) {
	switch {
	case row.ExtraFrom.IsZero():
		return "Minimum only", "until it's paid off"
	case !row.NextMonth.IsZero() && !row.ExtraFrom.After(row.NextMonth):
		return "Now", "it gets extra this month"
	}
	return monthShort(row.ExtraFrom), "once debts ahead of it are paid"
}

// debtNames lists debts as "A ($1.00), B ($2.00)".
func debtNames(ds []debt.Debt) string {
	parts := make([]string, len(ds))
	for i, d := range ds {
		parts[i] = d.Name
		if d.Balance > 0 {
			parts[i] += " (" + d.Balance.String() + ")"
		}
	}
	return strings.Join(parts, ", ")
}

// planDebtCount is e.g. "5 debts in your plan".
func planDebtCount(n int) string {
	if n == 1 {
		return "1 debt in your plan"
	}
	return fmt.Sprintf("%d debts in your plan", n)
}

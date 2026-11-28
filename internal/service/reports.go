package service

import (
	"sort"
	"time"

	"github.com/lee5i3/debt-reducer/internal/debt"
)

// DebtReport is the Debt summary report: every debt in the plan, when it's
// paid off and what it costs, worked out from the tracked plan so it adds
// up to the same totals as the Plan page.
type DebtReport struct {
	Rows []DebtReportRow // in the order they're paid off

	Owed           debt.Money // what the debts in the plan owe now
	StartTotal     debt.Money // what they owed when the plan started
	InterestAhead  debt.Money
	InterestPaid   debt.Money
	TotalToPay     debt.Money // what the rest of the plan pays
	MinimumTotal   debt.Money
	DebtFree       time.Time
	PaymentsToGo   int
	Inactive       []debt.Debt // listed but left out of the plan
	PaidOff        []debt.Debt // nothing left to pay
	MonthlyPayment debt.Money
}

// DebtReportRow is one debt in the Debt summary.
type DebtReportRow struct {
	Order    int       // 1 for the debt the plan pays off first; debts paid off the same month share it
	Debt     debt.Debt // as stored: starting amount and date, promotions, target
	Owed     debt.Money
	PaidOff  time.Time // the month the plan pays it off (zero: not in the plan's months)
	Payments int       // payments left until then, this month included

	InterestAhead debt.Money
	TotalToPay    debt.Money // what the rest of the plan pays it
	PaidSoFar     debt.Money // in months already marked
	InterestPaid  debt.Money
	MonthsPaid    int // marked months it was paid in

	NextMonth   time.Time
	NextPayment debt.Money
	NextExtra   debt.Money // the part of the next payment above the minimum
	ExtraFrom   time.Time  // first month it gets more than its minimum (zero: never)
	Primary     bool
	SharePct    int // of what the plan's debts owe now
}

// SummarizeDebts builds the Debt summary from the tracked plan and the
// stored debts.
func SummarizeDebts(tp *TrackedPlan, stored []debt.Debt) *DebtReport {
	r := &DebtReport{
		StartTotal:     tp.StartTotal,
		MinimumTotal:   tp.MinimumTotal,
		MonthlyPayment: tp.MonthlyBudget,
		DebtFree:       tp.DebtFree(),
		PaymentsToGo:   tp.MonthsLeft(),
	}
	rows := map[int64]*DebtReportRow{}
	var order []int64
	upcoming := 0
	for _, m := range tp.Months {
		if m.Upcoming() {
			upcoming++
		}
		for _, d := range m.Debts {
			row := rows[d.DebtID]
			if row == nil {
				row = &DebtReportRow{}
				rows[d.DebtID] = row
				order = append(order, d.DebtID)
			}
			// Months done, and debts already marked in the month under way,
			// are paid: what's owed now is after them, as on the Debts page.
			if !m.Upcoming() || d.Marked() {
				row.PaidSoFar += d.Paid
				row.InterestPaid += d.Interest
				if d.Paid > 0 {
					row.MonthsPaid++
				}
				continue
			}
			if row.NextMonth.IsZero() {
				row.NextMonth, row.Owed = m.Month, d.Before
				row.NextPayment, row.NextExtra = d.Paid, max(d.Paid-d.Minimum, 0)
			}
			if row.ExtraFrom.IsZero() && d.Paid > d.Minimum && d.Role != debt.RolePaidOff {
				row.ExtraFrom = m.Month
			}
			row.InterestAhead += d.Interest
			row.TotalToPay += d.Paid
			if d.Role == debt.RolePaidOff && row.PaidOff.IsZero() {
				row.PaidOff, row.Payments = m.Month, upcoming
			}
		}
	}

	byID := map[int64]debt.Debt{}
	for _, d := range stored {
		byID[d.ID] = d
	}
	for _, id := range order {
		row := rows[id]
		r.InterestPaid += row.InterestPaid
		r.InterestAhead += row.InterestAhead
		d, ok := byID[id]
		if !ok || row.NextMonth.IsZero() {
			continue // gone since, or only in months already marked
		}
		row.Debt = d
		row.Primary = id == tp.PrimaryID
		r.Rows = append(r.Rows, *row)
		r.Owed += row.Owed
		r.TotalToPay += row.TotalToPay
	}
	for i := range r.Rows {
		if r.Owed > 0 {
			r.Rows[i].SharePct = int((r.Rows[i].Owed*100 + r.Owed/2) / r.Owed)
		}
	}
	sort.SliceStable(r.Rows, func(i, j int) bool {
		a, b := r.Rows[i].PaidOff, r.Rows[j].PaidOff
		if a.IsZero() != b.IsZero() {
			return b.IsZero()
		}
		return a.Before(b)
	})
	for i := range r.Rows {
		switch {
		case i > 0 && r.Rows[i].PaidOff.Equal(r.Rows[i-1].PaidOff):
			r.Rows[i].Order = r.Rows[i-1].Order // paid off in the same month
		default:
			r.Rows[i].Order = i + 1
		}
	}

	inPlan := map[int64]bool{}
	for _, row := range r.Rows {
		inPlan[row.Debt.ID] = true
	}
	for _, d := range stored {
		switch {
		case d.Inactive:
			r.Inactive = append(r.Inactive, d)
		case !inPlan[d.ID]:
			r.PaidOff = append(r.PaidOff, d)
		}
	}
	return r
}

// MaxInterest is the largest interest to come of any row (for bars).
func (r *DebtReport) MaxInterest() debt.Money {
	var m debt.Money
	for _, row := range r.Rows {
		m = max(m, row.InterestAhead)
	}
	return m
}

package service

import (
	"testing"

	"github.com/lee5i3/debt-reducer/internal/debt"
)

func TestSummarizeDebtsAddsUp(t *testing.T) {
	f := newFixture(t)
	sep := setUpSep(t, f) // Visa 24.99% and Store 18%, $500 a month
	if err := f.plans.Mark(f.ctx, sep, debt.MonthPaid); err != nil {
		t.Fatal(err)
	}
	if _, err := f.debts.Create(f.ctx, debt.Debt{Name: "Old Loan", Type: debt.TypeLoan, Balance: debt.FromDollars(900),
		APR: 5, MinimumPayment: debt.FromDollars(50), DueDay: 1, StartDate: sep, Inactive: true}); err != nil {
		t.Fatal(err)
	}
	tp := f.tracked(t)
	stored, err := f.debts.List(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	r := SummarizeDebts(tp, stored)

	if len(r.Rows) != 2 {
		t.Fatalf("rows = %d, want Visa and Store", len(r.Rows))
	}
	// In the order they're paid off, numbered 1, 2, ...
	if r.Rows[1].PaidOff.Before(r.Rows[0].PaidOff) {
		t.Errorf("order: %s %s then %s %s", r.Rows[0].Debt.Name, r.Rows[0].PaidOff.Format("Jan 2006"), r.Rows[1].Debt.Name, r.Rows[1].PaidOff.Format("Jan 2006"))
	}
	if r.Rows[0].Order != 1 || r.Rows[1].Order != 2 {
		t.Errorf("numbers %d, %d; want 1, 2", r.Rows[0].Order, r.Rows[1].Order)
	}

	// The same totals as the Plan page.
	if r.Owed != tp.Owed {
		t.Errorf("owed %s, plan says %s", r.Owed, tp.Owed)
	}
	if r.InterestAhead != tp.InterestAhead() || r.InterestPaid != tp.InterestPaid() {
		t.Errorf("interest %s ahead / %s paid, plan says %s / %s", r.InterestAhead, r.InterestPaid, tp.InterestAhead(), tp.InterestPaid())
	}

	// A debt marked paid in the month under way counts as paid: what it
	// owes is after that payment, as on the Debts page.
	id := f.ids(t)
	oct := sep.AddDate(0, 1, 0)
	if err := f.plans.MarkDebt(f.ctx, oct, id["Store"], debt.MonthPaid); err != nil {
		t.Fatal(err)
	}
	marked := SummarizeDebts(f.tracked(t), stored)
	for _, row := range marked.Rows {
		if row.Debt.Name != "Store" {
			continue
		}
		left, err := f.plans.Remaining(f.ctx)
		if err != nil {
			t.Fatal(err)
		}
		if row.Owed != left[row.Debt.ID].Balance || row.MonthsPaid != 2 || !row.NextMonth.After(oct) {
			t.Errorf("Store after marking October: owed %s (left %s), %d months paid, next %s", row.Owed, left[row.Debt.ID].Balance, row.MonthsPaid, row.NextMonth.Format("Jan 2006"))
		}
	}
	if got, want := marked.InterestAhead+marked.InterestPaid, r.InterestAhead+r.InterestPaid; got != want {
		t.Errorf("marking moved interest from ahead to paid, but the total changed: %s vs %s", got, want)
	}
	if err := f.plans.UndoDebt(f.ctx, oct, id["Store"]); err != nil {
		t.Fatal(err)
	}
	if !r.DebtFree.Equal(tp.DebtFree()) || r.PaymentsToGo != tp.MonthsLeft() {
		t.Errorf("debt free %s in %d, plan says %s in %d", r.DebtFree.Format("Jan 2006"), r.PaymentsToGo, tp.DebtFree().Format("Jan 2006"), tp.MonthsLeft())
	}

	var interest, paid, total debt.Money
	share := 0
	for _, row := range r.Rows {
		interest += row.InterestAhead
		paid += row.PaidSoFar
		total += row.TotalToPay
		share += row.SharePct
		// Paying a debt off pays what's owed plus its interest, to the cent.
		if row.TotalToPay != row.Owed+row.InterestAhead {
			t.Errorf("%s: total %s, want owed %s + interest %s", row.Debt.Name, row.TotalToPay, row.Owed, row.InterestAhead)
		}
		if row.MonthsPaid != 1 || row.PaidSoFar <= 0 || row.InterestPaid <= 0 {
			t.Errorf("%s: %d months paid, %s paid, %s interest paid; want September's", row.Debt.Name, row.MonthsPaid, row.PaidSoFar, row.InterestPaid)
		}
		if row.NextPayment < row.Debt.MinimumPayment || row.Payments < 1 {
			t.Errorf("%s: next payment %s, %d payments", row.Debt.Name, row.NextPayment, row.Payments)
		}
	}
	if interest != r.InterestAhead || paid != tp.PaidSoFar || total != r.TotalToPay {
		t.Errorf("rows add up to %s interest / %s paid / %s total; report %s / %s / %s", interest, paid, total, r.InterestAhead, tp.PaidSoFar, r.TotalToPay)
	}
	if share < 99 || share > 101 {
		t.Errorf("shares add up to %d%%", share)
	}

	// A debt shows extra on its next payment exactly when it gets extra this
	// month; with $500 a month some debt does.
	getsExtra := 0
	for _, row := range r.Rows {
		now := !row.ExtraFrom.IsZero() && row.ExtraFrom.Equal(row.NextMonth)
		if now != (row.NextExtra > 0) {
			t.Errorf("%s: extra from %s but %s extra next payment", row.Debt.Name, row.ExtraFrom.Format("Jan 2006"), row.NextExtra)
		}
		if now {
			getsExtra++
		}
	}
	if getsExtra == 0 {
		t.Error("no debt gets the extra this month")
	}
	if r.MaxInterest() != max(r.Rows[0].InterestAhead, r.Rows[1].InterestAhead) {
		t.Errorf("max interest %s", r.MaxInterest())
	}

	if len(r.Inactive) != 1 || r.Inactive[0].Name != "Old Loan" || len(r.PaidOff) != 0 {
		t.Errorf("inactive %v, paid off %v", r.Inactive, r.PaidOff)
	}
}

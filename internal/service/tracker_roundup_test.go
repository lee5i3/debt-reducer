package service

import (
	"testing"
	"time"

	"github.com/lee5i3/debt-reducer/internal/debt"
)

// Round-up (on by default) pays each minimum in whole dollars; turned off,
// the plan pays the exact minimums.
func TestRoundUpPayments(t *testing.T) {
	f := newFixture(t)
	if _, err := f.debts.Create(f.ctx, debt.Debt{
		Name: "Sofi", Type: debt.TypeLoan, Balance: debt.FromDollars(5000), APR: 9, MinimumPayment: 22897, DueDay: 5,
	}); err != nil {
		t.Fatal(err)
	}
	sep := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.Local)
	if err := f.plans.Setup(f.ctx, debt.Avalanche, debt.Order{}, 0, debt.FromDollars(50), sep); err != nil {
		t.Fatal(err)
	}

	prefs, err := f.settings.Preferences(f.ctx)
	if err != nil || !prefs.RoundUp {
		t.Fatalf("round-up should be on by default: %+v %v", prefs, err)
	}
	tp := f.tracked(t)
	// Minimums $120 + $35 + $228.97 -> $229, plus $50 extra.
	if tp.MinimumTotal != debt.FromDollars(384) || tp.MonthlyBudget != debt.FromDollars(434) {
		t.Errorf("minimums %s budget %s, want $384.00 and $434.00", tp.MinimumTotal, tp.MonthlyBudget)
	}
	if r := row(t, tp.Next(), "Sofi"); r.Minimum != debt.FromDollars(229) {
		t.Errorf("Sofi minimum %s, want $229.00", r.Minimum)
	}
	for _, m := range tp.Months {
		for _, d := range m.Debts {
			if d.Paid%100 != 0 && d.Role != debt.RolePaidOff {
				t.Errorf("%s %s pays %s: cents in a payment that doesn't clear the debt", m.Month.Format("Jan 2006"), d.Name, d.Paid)
			}
		}
	}

	prefs.RoundUp = false
	if err := f.settings.SavePreferences(f.ctx, prefs); err != nil {
		t.Fatal(err)
	}
	tp = f.tracked(t)
	if r := row(t, tp.Next(), "Sofi"); r.Minimum != 22897 || tp.MinimumTotal != 38397 {
		t.Errorf("round-up off: Sofi minimum %s, total %s; want $228.97 and $383.97", r.Minimum, tp.MinimumTotal)
	}
}

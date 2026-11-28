package service

import (
	"errors"
	"testing"
	"time"

	"github.com/lee5i3/debt-reducer/internal/debt"
)

// ids maps debt names to IDs.
func (f fixture) ids(t *testing.T) map[string]int64 {
	t.Helper()
	all, err := f.debts.List(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, d := range all {
		out[d.Name] = d.ID
	}
	return out
}

// row is a debt's row in a plan month.
func row(t *testing.T, m *PlanMonth, name string) debt.MonthDebt {
	t.Helper()
	for _, d := range m.Debts {
		if d.Name == name {
			return d
		}
	}
	t.Fatalf("%s not in %s", name, m.Month.Format("Jan 2006"))
	return debt.MonthDebt{}
}

func setUpSep(t *testing.T, f fixture) time.Time {
	t.Helper()
	sep := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.Local)
	if err := f.plans.Setup(f.ctx, debt.Avalanche, debt.Order{}, debt.FromDollars(500), 0, sep); err != nil {
		t.Fatal(err)
	}
	return sep
}

func TestMarkDebtsOneAtATime(t *testing.T) {
	f := newFixture(t)
	sep := setUpSep(t, f)
	id := f.ids(t)
	start := f.balances(t)
	planned := f.tracked(t).Next()
	visa := row(t, planned, "Visa")

	// Visa paid: September stays the month to mark, with Visa's payment counted.
	if err := f.plans.MarkDebt(f.ctx, sep, id["Visa"], debt.MonthPaid); err != nil {
		t.Fatal(err)
	}
	tp := f.tracked(t)
	next := tp.Next()
	if !next.Month.Equal(sep) || !next.CanUndo {
		t.Fatalf("next = %s (undo %v), want September still open and undoable", next.Month.Format("Jan 2006"), next.CanUndo)
	}
	if paid, skipped, total := next.Marks(); paid != 1 || skipped != 0 || total != 2 {
		t.Errorf("marks = %d paid %d skipped of %d, want 1/0/2", paid, skipped, total)
	}
	if r := row(t, next, "Visa"); r.Status != debt.MonthPaid || r.Paid != visa.Paid {
		t.Errorf("Visa row %+v, want paid %s", r, visa.Paid)
	}
	if r := row(t, next, "Store"); r.Marked() {
		t.Errorf("Store row %+v, want unmarked", r)
	}
	if next.Paid != planned.Paid {
		t.Errorf("month total %s, want the planned %s", next.Paid, planned.Paid)
	}
	b := f.balances(t)
	if b["Visa"] != visa.Left || b["Store"] != start["Store"] {
		t.Errorf("balances %v, want Visa %s and Store unchanged %s", b, visa.Left, start["Store"])
	}

	// Each debt is marked once, and only in the month under way.
	if err := f.plans.MarkDebt(f.ctx, sep, id["Visa"], debt.MonthSkipped); !errors.Is(err, ErrInvalid) {
		t.Errorf("marking Visa twice: want ErrInvalid, got %v", err)
	}
	if err := f.plans.MarkDebt(f.ctx, sep.AddDate(0, 1, 0), id["Store"], debt.MonthPaid); !errors.Is(err, ErrInvalid) {
		t.Errorf("marking October early: want ErrInvalid, got %v", err)
	}
	if err := f.plans.MarkDebt(f.ctx, sep, 999, debt.MonthPaid); !errors.Is(err, ErrInvalid) {
		t.Errorf("marking a debt not in the plan: want ErrInvalid, got %v", err)
	}

	// Store skipped: every debt is marked, so September is done and October opens.
	if err := f.plans.MarkDebt(f.ctx, sep, id["Store"], debt.MonthSkipped); err != nil {
		t.Fatal(err)
	}
	tp = f.tracked(t)
	done := tp.Months[0]
	if done.Status != debt.MonthPaid || !tp.Next().Month.Equal(sep.AddDate(0, 1, 0)) || !done.CanUndo {
		t.Fatalf("September status %q undo %v, next %s; want paid, undoable, October next", done.Status, done.CanUndo, tp.Next().Month.Format("Jan 2006"))
	}
	store := row(t, &done, "Store")
	if store.Status != debt.MonthSkipped || store.Paid != 0 || store.Role != debt.RoleSkipped || store.Left != start["Store"]+store.Interest {
		t.Errorf("Store row %+v, want skipped: interest only", store)
	}
	if done.Paid != visa.Paid {
		t.Errorf("September paid %s, want only Visa's %s", done.Paid, visa.Paid)
	}

	// Undo Store: September opens again with Visa still paid.
	if err := f.plans.UndoDebt(f.ctx, sep, id["Store"]); err != nil {
		t.Fatal(err)
	}
	next = f.tracked(t).Next()
	if !next.Month.Equal(sep) || row(t, next, "Visa").Status != debt.MonthPaid || row(t, next, "Store").Marked() {
		t.Fatalf("after undoing Store: next %s, rows %+v", next.Month.Format("Jan 2006"), next.Debts)
	}
	if err := f.plans.UndoDebt(f.ctx, sep, id["Store"]); !errors.Is(err, ErrInvalid) {
		t.Errorf("undoing an unmarked debt: want ErrInvalid, got %v", err)
	}

	// Undo Visa: nothing marked, balances back where they started.
	if err := f.plans.UndoDebt(f.ctx, sep, id["Visa"]); err != nil {
		t.Fatal(err)
	}
	if b := f.balances(t); b["Visa"] != start["Visa"] || b["Store"] != start["Store"] {
		t.Errorf("balances %v, want %v", b, start)
	}
	if next := f.tracked(t).Next(); next.CanUndo {
		t.Error("nothing marked: nothing to undo")
	}
}

// A skipped debt's money isn't paid to the others: the rest keep their
// planned amounts, and the month's total drops.
func TestSkippedDebtMoneyIsNotPaidElsewhere(t *testing.T) {
	f := newFixture(t)
	sep := setUpSep(t, f)
	id := f.ids(t)
	planned := f.tracked(t).Next()

	if err := f.plans.MarkDebt(f.ctx, sep, id["Store"], debt.MonthSkipped); err != nil {
		t.Fatal(err)
	}
	next := f.tracked(t).Next()
	if got, want := row(t, next, "Visa").Paid, row(t, planned, "Visa").Paid; got != want {
		t.Errorf("Visa gets %s, want its planned %s", got, want)
	}
	if got, want := next.Paid, planned.Paid-row(t, planned, "Store").Paid; got != want {
		t.Errorf("month total %s, want %s", got, want)
	}

	// October starts from Store's balance plus September's interest.
	if err := f.plans.MarkDebt(f.ctx, sep, id["Visa"], debt.MonthPaid); err != nil {
		t.Fatal(err)
	}
	oct := f.tracked(t).Next()
	if got, want := row(t, oct, "Store").Before, row(t, planned, "Store").Before+row(t, planned, "Store").Interest; got != want {
		t.Errorf("October Store starts at %s, want %s", got, want)
	}
}

// Changing the plan while a month is under way (here a primary debt) keeps
// the month's total: what's been paid on marked debts counts against it,
// and the debts not marked yet get the rest. Nothing is lost or paid twice.
func TestPlanChangeMidMonthKeepsTheMonthsTotal(t *testing.T) {
	f := newFixture(t)
	sep := setUpSep(t, f) // $500 a month: Visa (24.99%) gets the extra
	id := f.ids(t)
	planned := f.tracked(t).Next()
	if planned.Paid != debt.FromDollars(500) {
		t.Fatalf("planned %s, want $500.00", planned.Paid)
	}

	// Store paid its minimum, then becomes primary: the extra it can no
	// longer get this month stays with Visa.
	if err := f.plans.MarkDebt(f.ctx, sep, id["Store"], debt.MonthPaid); err != nil {
		t.Fatal(err)
	}
	storePaid := row(t, f.tracked(t).Next(), "Store").Paid
	if err := f.settings.SetPrimary(f.ctx, id["Store"]); err != nil {
		t.Fatal(err)
	}
	next := f.tracked(t).Next()
	if next.Paid != debt.FromDollars(500) {
		t.Errorf("month total %s after the change, want $500.00", next.Paid)
	}
	if got, want := row(t, next, "Visa").Paid, debt.FromDollars(500)-storePaid; got != want {
		t.Errorf("Visa gets %s, want the rest %s", got, want)
	}

	// The other way round: Visa paid with the extra, then Store becomes
	// primary. Store gets what's left of the $500, not the extra again.
	if err := f.settings.SetPrimary(f.ctx, 0); err != nil {
		t.Fatal(err)
	}
	if err := f.plans.UndoDebt(f.ctx, sep, id["Store"]); err != nil {
		t.Fatal(err)
	}
	if err := f.plans.MarkDebt(f.ctx, sep, id["Visa"], debt.MonthPaid); err != nil {
		t.Fatal(err)
	}
	visaPaid := row(t, f.tracked(t).Next(), "Visa").Paid
	if err := f.settings.SetPrimary(f.ctx, id["Store"]); err != nil {
		t.Fatal(err)
	}
	next = f.tracked(t).Next()
	if next.Paid != debt.FromDollars(500) {
		t.Errorf("month total %s after the change, want $500.00", next.Paid)
	}
	if got, want := row(t, next, "Store").Paid, debt.FromDollars(500)-visaPaid; got != want {
		t.Errorf("Store gets %s, want what's left %s", got, want)
	}
}

// The month's Paid / Skip mark every debt not marked yet.
func TestMarkMonthFinishesTheRest(t *testing.T) {
	f := newFixture(t)
	sep := setUpSep(t, f)
	id := f.ids(t)

	if err := f.plans.MarkDebt(f.ctx, sep, id["Visa"], debt.MonthSkipped); err != nil {
		t.Fatal(err)
	}
	if err := f.plans.Mark(f.ctx, sep, debt.MonthPaid); err != nil {
		t.Fatal(err)
	}
	done := f.tracked(t).Months[0]
	if done.Status != debt.MonthPaid || row(t, &done, "Visa").Status != debt.MonthSkipped || row(t, &done, "Store").Status != debt.MonthPaid {
		t.Errorf("September %q rows %+v, want Visa skipped and Store paid", done.Status, done.Debts)
	}

	// Every debt skipped: the month is skipped.
	oct := sep.AddDate(0, 1, 0)
	if err := f.plans.MarkDebt(f.ctx, oct, id["Visa"], debt.MonthSkipped); err != nil {
		t.Fatal(err)
	}
	if err := f.plans.Mark(f.ctx, oct, debt.MonthSkipped); err != nil {
		t.Fatal(err)
	}
	if got := f.tracked(t).Months[1].Status; got != debt.MonthSkipped {
		t.Errorf("October status %q, want skip", got)
	}
}

// Only the latest month can be undone: while the month under way has marks,
// the month before it is closed.
func TestUndoOnlyTheLatestMonth(t *testing.T) {
	f := newFixture(t)
	sep := setUpSep(t, f)
	id := f.ids(t)
	oct := sep.AddDate(0, 1, 0)

	if err := f.plans.Mark(f.ctx, sep, debt.MonthPaid); err != nil {
		t.Fatal(err)
	}
	if err := f.plans.MarkDebt(f.ctx, oct, id["Visa"], debt.MonthPaid); err != nil {
		t.Fatal(err)
	}
	tp := f.tracked(t)
	if tp.Months[0].CanUndo {
		t.Error("September can't be undone while October has marks")
	}
	if err := f.plans.Undo(f.ctx, sep); !errors.Is(err, ErrInvalid) {
		t.Errorf("undo September: want ErrInvalid, got %v", err)
	}
	if err := f.plans.UndoDebt(f.ctx, sep, id["Visa"]); !errors.Is(err, ErrInvalid) {
		t.Errorf("undo September's Visa: want ErrInvalid, got %v", err)
	}

	// Undo October as a whole, then September can be changed again.
	if err := f.plans.Undo(f.ctx, oct); err != nil {
		t.Fatal(err)
	}
	if !f.tracked(t).Months[0].CanUndo {
		t.Error("September should be undoable again")
	}
	if err := f.plans.UndoDebt(f.ctx, sep, id["Store"]); err != nil {
		t.Fatal(err)
	}
	next := f.tracked(t).Next()
	if !next.Month.Equal(sep) || row(t, next, "Visa").Status != debt.MonthPaid || row(t, next, "Store").Marked() {
		t.Errorf("September reopened: %+v", next.Debts)
	}
}

// Skipping a promotional account leaves it short; the plan's suggestion
// is one amount that clears it, not an estimate that needs topping up.
func TestPromoFixIsEnoughInOneGo(t *testing.T) {
	f := newFixture(t)
	if _, err := f.debts.Create(f.ctx, debt.Debt{
		Name: "Home Depot", Type: debt.TypePromo, Balance: 112590, MinimumPayment: debt.FromDollars(100), DueDay: 8,
		StartDate: time.Date(2026, time.September, 1, 0, 0, 0, 0, time.Local),
		Promos:    []debt.PromoItem{{Remaining: 112590, Ends: time.Date(2026, time.December, 31, 0, 0, 0, 0, time.Local)}},
	}); err != nil {
		t.Fatal(err)
	}
	sep := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.Local)
	if err := f.plans.Setup(f.ctx, debt.Avalanche, debt.Order{}, 0, debt.FromDollars(50), sep); err != nil {
		t.Fatal(err)
	}
	if err := f.plans.MarkDebt(f.ctx, sep, f.ids(t)["Home Depot"], debt.MonthSkipped); err != nil {
		t.Fatal(err)
	}
	tp := f.tracked(t)
	if len(tp.PromoMisses) != 1 || tp.PromoFix <= 0 || tp.PromoFix%100 != 0 {
		t.Fatalf("misses %+v fix %s, want one short purchase and a whole-dollar fix", tp.PromoMisses, tp.PromoFix)
	}
	fix := tp.PromoFix

	// A dollar less still falls short...
	if err := f.plans.Setup(f.ctx, debt.Avalanche, debt.Order{}, 0, debt.FromDollars(50)+fix-100, sep); err != nil {
		t.Fatal(err)
	}
	if tp := f.tracked(t); len(tp.PromoMisses) == 0 {
		t.Error("a dollar less than the fix cleared it: the fix isn't the smallest")
	}
	// ...and the suggested amount clears it, with nothing more asked.
	if err := f.plans.Setup(f.ctx, debt.Avalanche, debt.Order{}, 0, debt.FromDollars(50)+fix, sep); err != nil {
		t.Fatal(err)
	}
	if tp := f.tracked(t); len(tp.PromoMisses) != 0 || tp.PromoFix != 0 {
		t.Errorf("after adding %s: misses %+v, fix %s; want none", fix, tp.PromoMisses, tp.PromoFix)
	}
}

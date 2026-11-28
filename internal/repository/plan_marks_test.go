package repository

import (
	"context"
	"testing"
	"time"

	"github.com/lee5i3/debt-reducer/internal/debt"
	"github.com/lee5i3/debt-reducer/internal/storage"
)

// A month with only some debts marked keeps each debt's status, and
// clearing an edit or one-time payment doesn't drop it.
func TestRecordKeepsDebtMarks(t *testing.T) {
	db, err := storage.OpenPath(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewPlanRepository(db)
	ctx := context.Background()
	dec := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)

	extra := debt.FromDollars(50)
	if err := repo.SetExtra(ctx, dec, &extra); err != nil {
		t.Fatal(err)
	}
	rec := debt.MonthRecord{Month: dec, Debts: []debt.MonthDebt{
		{DebtID: 1, Name: "Visa", Paid: debt.FromDollars(100), Status: debt.MonthPaid},
		{DebtID: 2, Name: "Store", Interest: 450, Role: debt.RoleSkipped, Status: debt.MonthSkipped},
	}}
	if err := repo.Record(ctx, rec); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetExtra(ctx, dec, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetOverride(ctx, dec, nil); err != nil {
		t.Fatal(err)
	}

	months, err := repo.Months(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(months) != 1 || months[0].Marked() || len(months[0].Debts) != 2 {
		t.Fatalf("months = %+v, want December still open with its two marks", months)
	}
	if got := months[0].Debts; got[0].Status != debt.MonthPaid || got[1].Status != debt.MonthSkipped {
		t.Errorf("statuses %q, %q; want paid, skip", got[0].Status, got[1].Status)
	}

	// Undo clears the marks and, with nothing else stored, the month.
	if err := repo.Undo(ctx, dec); err != nil {
		t.Fatal(err)
	}
	if months, _ := repo.Months(ctx); len(months) != 0 {
		t.Errorf("after undo: %+v", months)
	}
}

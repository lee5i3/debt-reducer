package service

import (
	"time"

	"github.com/lee5i3/debt-reducer/internal/debt"
)

// replay works out what's left on each debt: it starts from the amount the
// debt was entered with (as of its start date) and applies every marked
// plan month from that date's month on, in order, using the payment,
// interest and minimum recorded when the month was marked. Marked months
// are history: a debt that wasn't in one (inactive then, or added later)
// is never added to it, so a reactivated debt picks up from the next
// unmarked month with the amount it had. Promotional purchases are paid
// down earliest-expiring first.
//
// It returns each debt with Balance (and Promos) set to what's left, and
// the per-debt rows for each marked month, recomputed the same way so
// history stays consistent if a starting amount is corrected later.
func replay(debts []debt.Debt, marked []debt.MonthRecord) (map[int64]debt.Debt, [][]debt.MonthDebt) {
	left := make(map[int64]debt.Debt, len(debts))
	for _, d := range debts {
		d.Promos = append([]debt.PromoItem(nil), d.Promos...)
		left[d.ID] = d
	}

	history := make([][]debt.MonthDebt, len(marked))
	for i, m := range marked {
		for _, row := range m.Debts {
			if row.Status == "" {
				row.Status = m.Status // stored before debts were marked one by one
			}
			d, ok := left[row.DebtID]
			if !ok || m.Month.Before(FirstOfMonth(d.StartDate)) {
				// A deleted debt, or a month before its starting amount:
				// show what was recorded, change nothing.
				history[i] = append(history[i], row)
				continue
			}
			var r debt.MonthDebt
			left[d.ID], r = applyRecorded(d, row.Status, row)
			history[i] = append(history[i], r)
		}
	}
	return left, history
}

// applyRecorded applies a month as it was marked: the payment, interest
// and minimum recorded then stay as they are, even if the debt's minimum or
// APR is edited later. Only the balances follow the debt's starting amount.
func applyRecorded(d debt.Debt, status string, row debt.MonthDebt) (debt.Debt, debt.MonthDebt) {
	before := d.Balance
	interest, paid := row.Interest, row.Paid
	if status == debt.MonthSkipped {
		paid = 0
	}
	d.Balance = max(before+interest-paid, 0)
	d.PayPromos(paid - interest)

	role := row.Role
	switch {
	case status == debt.MonthSkipped:
		role = debt.RoleSkipped
	case d.Balance == 0 && before > 0:
		role = debt.RolePaidOff
	case role == debt.RolePaidOff:
		role = debt.RoleExtra // no longer clears it (starting amount changed)
	}
	return d, debt.MonthDebt{
		DebtID: d.ID, Name: d.Name, Before: before, Interest: interest,
		Paid: paid, Minimum: min(row.Minimum, paid), Left: d.Balance, Role: role, Status: status,
	}
}

// startOrToday is a debt's start date, or today if it has none.
func startOrToday(d debt.Debt, today time.Time) time.Time {
	if d.StartDate.IsZero() {
		return today
	}
	return d.StartDate
}

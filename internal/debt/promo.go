package debt

import (
	"sort"
	"time"
)

// PromoMiss is a promotional purchase the plan can't clear before it
// expires: Left is still owed on it after its last payment before Ends.
type PromoMiss struct {
	DebtID int64     `json:"debtId"`
	Debt   string    `json:"debt"`
	Ends   time.Time `json:"ends"`
	Left   Money     `json:"left"`
	// Owed is what was left on the purchase when the plan started, and
	// Payments how many payments before it ends the plan can still change
	// (not months already marked or set by hand).
	Owed     Money `json:"owed"`
	Payments int   `json:"payments"`
	// Target is a payoff target the user set (Debt.PayoffBy), not a
	// promotion: Ends is the target month and Owed the debt's balance.
	Target bool `json:"target,omitempty"`
}

// PaidInTime is what the plan pays off the purchase before it ends.
func (m PromoMiss) PaidInTime() Money { return max(m.Owed-m.Left, 0) }

// PerMonth is about how much more each payment would need to clear the
// purchase in time, rounded up to the dollar. Deadline money comes before
// the strategy's extra, so raising the monthly payment by this goes to it.
func (m PromoMiss) PerMonth() Money {
	if m.Payments < 1 {
		return m.Left
	}
	per := (m.Left + Money(m.Payments) - 1) / Money(m.Payments)
	return (per + 99) / 100 * 100
}

// PayPromos takes principal off a promotional account's purchases, earliest
// expiring first (they're kept in that order). Negative principal (interest
// added) goes on the last purchase.
func (d *Debt) PayPromos(principal Money) {
	if len(d.Promos) == 0 || principal == 0 {
		return
	}
	if principal < 0 {
		d.Promos[len(d.Promos)-1].Remaining -= principal
		return
	}
	for i := range d.Promos {
		take := min(d.Promos[i].Remaining, principal)
		d.Promos[i].Remaining -= take
		principal -= take
		if principal == 0 {
			return
		}
	}
}

// sortPromos orders purchases earliest expiring first, the order payments
// clear them in.
func sortPromos(promos []PromoItem) []PromoItem {
	out := append([]PromoItem(nil), promos...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Ends.Before(out[j].Ends) })
	return out
}

// promoDue is what a promotional account has to be paid this period so
// that, paying the same way every period from now on, each purchase is
// cleared before it expires. Payments clear purchases earliest expiring
// first, so a purchase is only clear once everything expiring before it is
// too: for each purchase the total owed up to and including it is spread
// over the payments left before it ends, and the largest share is due.
// Purchases with no payment left before they end can't be saved and set no
// deadline (they still count toward the ones after them).
func promoDue(promos []PromoItem, start time.Time, period, dueDay int) Money {
	var due, owed Money
	for _, p := range promos {
		owed += p.Remaining
		if p.Remaining <= 0 {
			continue
		}
		n := paymentsLeft(p.Ends, start, period, dueDay)
		if n == 0 {
			continue
		}
		due = max(due, (owed+Money(n)-1)/Money(n)) // round up to the cent
	}
	return due
}

// paymentsLeft counts the periods from period on whose payment falls
// before end.
func paymentsLeft(end, start time.Time, period, dueDay int) int {
	n := 0
	for q := period; q < period+DefaultMaxMonths && dueDate(start, q, dueDay).Before(end); q++ {
		n++
	}
	return n
}

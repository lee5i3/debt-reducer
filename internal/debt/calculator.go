package debt

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// DefaultMaxMonths caps a simulation at 50 years.
const DefaultMaxMonths = 600

var (
	// ErrNoDebts is returned when there is nothing to calculate.
	ErrNoDebts = errors.New("no debts added yet")
	// ErrBudgetTooLow is returned when the budget does not cover all minimums.
	ErrBudgetTooLow = errors.New("monthly budget is less than the sum of minimum payments")
	// ErrNeverPaidOff is returned when payments cannot outpace interest.
	ErrNeverPaidOff = errors.New("debts are not paid off within the maximum schedule length; payments may not cover interest")
)

// Calculator builds payoff plans.
type Calculator struct {
	MaxMonths int
}

// NewCalculator returns a Calculator with default settings.
func NewCalculator() *Calculator {
	return &Calculator{MaxMonths: DefaultMaxMonths}
}

// MinimumTotal returns the sum of all minimum payments.
func MinimumTotal(debts []Debt) Money {
	var total Money
	for _, d := range debts {
		total += d.MinimumPayment
	}
	return total
}

// Validate checks a single debt for obviously bad input.
func (d Debt) Validate() error {
	switch {
	case d.Name == "":
		return errors.New("debt name is required")
	case d.Balance <= 0:
		return fmt.Errorf("%s: balance must be greater than zero", d.Name)
	case d.APR < 0:
		return fmt.Errorf("%s: apr cannot be negative", d.Name)
	case d.MinimumPayment <= 0:
		return fmt.Errorf("%s: minimum payment must be greater than zero", d.Name)
	case d.Type != "" && !ValidType(d.Type):
		return fmt.Errorf("%s: unknown type %q", d.Name, d.Type)
	case d.Type == TypePromo && d.PromoTotal() < 0:
		return fmt.Errorf("%s: purchases can't have a negative amount left", d.Name)
	case d.DueDay < 0 || d.DueDay > 31:
		return fmt.Errorf("%s: due day must be between 1 and 31", d.Name)
	}
	return nil
}

type account struct {
	Debt
	index    int
	balance  Money
	interest Money
	paid     Money
	payoff   time.Time
	months   int
	order    int
	promos   []PromoItem // what's left on each purchase, earliest expiring first
	owed     []Money     // what each purchase owed when the plan started
	set      []int       // periods whose payment was set (Allocate), oldest first
}

// openPayments counts the payments before end that the plan can still
// change: months with a set amount (marked, or edited per account) don't
// count, as more money each month wouldn't reach them.
func (a *account) openPayments(end, start time.Time) int {
	n := paymentsLeft(end, start, 0, a.DueDay)
	for _, q := range a.set {
		if dueDate(start, q, a.DueDay).Before(end) {
			n--
		}
	}
	return max(n, 0)
}

// Plan simulates month-by-month payments starting at req.StartDate.
//
// Each period, every open debt accrues one month of interest (APR/12),
// receives its minimum payment, and any budget left over is applied to
// debts in the order chosen by the strategy. Minimums freed up by paid-off
// debts roll into the extra amount automatically because the budget stays
// constant.
//
// Promotional purchases come before the strategy: after the minimums, a
// promotional account gets what it needs to clear each purchase before it
// expires (see promoDue), soonest deadline first. Purchases the budget
// can't clear in time are listed in Plan.PromoMisses.
func (c *Calculator) Plan(req PlanRequest) (*Plan, error) {
	if len(req.Debts) == 0 {
		return nil, ErrNoDebts
	}
	if !req.Strategy.Valid() {
		return nil, fmt.Errorf("unknown strategy %q", req.Strategy)
	}
	for _, d := range req.Debts {
		if err := d.Validate(); err != nil {
			return nil, err
		}
	}

	minTotal := MinimumTotal(req.Debts)
	budget := req.MonthlyBudget
	if budget == 0 || req.Strategy == MinimumOnly {
		budget = minTotal
	}
	if budget < minTotal {
		return nil, fmt.Errorf("%w (budget %s, minimums %s)", ErrBudgetTooLow, budget, minTotal)
	}

	start := req.StartDate
	if start.IsZero() {
		start = time.Now()
	}
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.Local)

	maxMonths := c.MaxMonths
	if maxMonths <= 0 {
		maxMonths = DefaultMaxMonths
	}

	accounts := make([]*account, len(req.Debts))
	var startingBalance Money
	for i, d := range req.Debts {
		a := &account{Debt: d, index: i, balance: d.Balance, promos: sortPromos(d.Promos)}
		for _, p := range a.promos {
			a.owed = append(a.owed, p.Remaining)
		}
		accounts[i] = a
		startingBalance += d.Balance
	}

	plan := &Plan{
		Strategy:        req.Strategy,
		StartDate:       start,
		MonthlyBudget:   budget,
		StartingBalance: startingBalance,
	}

	paidOffCount := 0
	for period := 0; paidOffCount < len(accounts); period++ {
		if period >= maxMonths {
			return nil, ErrNeverPaidOff
		}

		month := Month{Number: period + 1}
		payments := make(map[int]*Payment)
		remaining := budget
		if req.Adjust != nil {
			remaining = req.Adjust(period, budget)
		}
		// Minimum-only plans don't roll freed-up minimums into other debts;
		// only money added on top of the budget is used as extra.
		extraOnly := max(remaining-budget, 0)

		var alloc map[int64]Money
		if req.Allocate != nil {
			alloc = req.Allocate(period)
		}

		// 1. Accrue interest and pay minimums (or the month's set amounts).
		for _, a := range accounts {
			if a.balance == 0 {
				continue
			}
			interest := MonthlyInterest(a.balance, a.APR)
			a.balance += interest
			a.interest += interest

			// An edited month can have less than the minimums; pay what there is.
			target := a.MinimumPayment
			if v, ok := alloc[a.ID]; ok {
				target = v
				a.set = append(a.set, period)
			}
			amt := minMoney(target, a.balance)
			if amt > remaining {
				amt = max(remaining, 0)
			}
			a.balance -= amt
			a.paid += amt
			remaining -= amt

			payments[a.index] = &Payment{
				DebtID:   a.ID,
				Debt:     a.Name,
				Date:     dueDate(start, period, a.DueDay),
				Amount:   amt,
				Interest: interest,
			}
		}

		if req.Strategy == MinimumOnly {
			remaining = min(remaining, extraOnly)
		}

		// 2. Top up promotional accounts so their purchases clear in time,
		// soonest deadline first. A month with set amounts pays what was set.
		for _, a := range promoOrder(accounts, start, period) {
			if remaining <= 0 {
				break
			}
			if _, ok := alloc[a.ID]; ok {
				continue
			}
			p := payments[a.index]
			due := promoDue(a.promos, start, period, a.DueDay) + p.Interest
			if req.RoundUp {
				due = UpToDollar(due)
			}
			amt := wholeUnlessClearing(min(max(due-p.Amount, 0), a.balance, remaining), a.balance, req.RoundUp)
			a.balance -= amt
			a.paid += amt
			remaining -= amt
			p.Amount += amt
		}

		// 3. Apply extra money by strategy priority.
		for _, a := range prioritize(accounts, req.Strategy, req.Order) {
			if remaining <= 0 {
				break
			}
			amt := wholeUnlessClearing(minMoney(remaining, a.balance), a.balance, req.RoundUp)
			a.balance -= amt
			a.paid += amt
			remaining -= amt
			payments[a.index].Amount += amt
		}

		// 4. Record results in original debt order.
		for _, a := range accounts {
			p, ok := payments[a.index]
			if !ok {
				continue
			}
			p.Principal = p.Amount - p.Interest
			p.Remaining = a.balance
			plan.PromoMisses = append(plan.PromoMisses, a.payPromos(p.Principal, start, period)...)
			if a.balance == 0 {
				p.PaidOff = true
				paidOffCount++
				a.payoff = p.Date
				a.months = period + 1
				a.order = paidOffCount
			}
			month.Payments = append(month.Payments, *p)
			month.TotalPaid += p.Amount
			month.TotalInterest += p.Interest
		}
		for _, a := range accounts {
			month.RemainingBalance += a.balance
		}
		sort.SliceStable(month.Payments, func(i, j int) bool {
			return month.Payments[i].Date.Before(month.Payments[j].Date)
		})
		month.Date = month.Payments[0].Date
		month.EndDate = month.Payments[len(month.Payments)-1].Date

		plan.Schedule = append(plan.Schedule, month)
		plan.TotalPaid += month.TotalPaid
		plan.TotalInterest += month.TotalInterest
	}

	plan.Months = len(plan.Schedule)
	for _, a := range accounts {
		if a.payoff.After(plan.DebtFreeDate) {
			plan.DebtFreeDate = a.payoff
		}
		plan.Debts = append(plan.Debts, DebtSummary{
			Name:            a.Name,
			StartingBalance: a.Debt.Balance,
			APR:             a.APR,
			PayoffOrder:     a.order,
			PayoffDate:      a.payoff,
			Months:          a.months,
			TotalInterest:   a.interest,
			TotalPaid:       a.paid,
		})
	}
	sort.SliceStable(plan.Debts, func(i, j int) bool {
		return plan.Debts[i].PayoffOrder < plan.Debts[j].PayoffOrder
	})

	return plan, nil
}

// Compare runs every strategy with the same inputs.
func (c *Calculator) Compare(req PlanRequest) ([]*Plan, error) {
	plans := make([]*Plan, 0, len(Strategies))
	for _, s := range Strategies {
		r := req
		r.Strategy = s
		p, err := c.Plan(r)
		if err != nil {
			if errors.Is(err, ErrNeverPaidOff) && s == MinimumOnly {
				continue // the baseline may legitimately never finish
			}
			return nil, fmt.Errorf("%s: %w", s.Label(), err)
		}
		plans = append(plans, p)
	}
	return plans, nil
}

// promoOrder returns the open promotional accounts with purchases still
// owing, the one whose next purchase expires soonest first.
func promoOrder(accounts []*account, start time.Time, period int) []*account {
	var out []*account
	next := map[*account]time.Time{}
	for _, a := range accounts {
		if a.balance == 0 {
			continue
		}
		for _, p := range a.promos {
			if p.Remaining > 0 && dueDate(start, period, a.DueDay).Before(p.Ends) {
				next[a] = p.Ends
				out = append(out, a)
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return next[out[i]].Before(next[out[j]]) })
	return out
}

// payPromos takes a period's principal off the account's purchases and
// returns those that this was the last payment for and are still owing.
func (a *account) payPromos(principal Money, start time.Time, period int) []PromoMiss {
	if len(a.promos) == 0 {
		return nil
	}
	d := Debt{Promos: a.promos}
	d.PayPromos(principal)
	var misses []PromoMiss
	this, next := dueDate(start, period, a.DueDay), dueDate(start, period+1, a.DueDay)
	for i, p := range a.promos {
		if p.Remaining > 0 && this.Before(p.Ends) && !next.Before(p.Ends) {
			misses = append(misses, PromoMiss{
				DebtID: a.ID, Debt: a.Name, Ends: p.Ends, Left: p.Remaining,
				Owed: a.owed[i], Payments: a.openPayments(p.Ends, start),
			})
		}
	}
	return misses
}

// prioritize returns open accounts ordered by who receives extra money first.
func prioritize(accounts []*account, s Strategy, o Order) []*account {
	open := make([]*account, 0, len(accounts))
	for _, a := range accounts {
		if a.balance > 0 {
			open = append(open, a)
		}
	}
	sort.SliceStable(open, func(i, j int) bool {
		a, b := open[i], open[j]
		switch s {
		case Snowball:
			if a.balance != b.balance {
				return a.balance < b.balance
			}
			return a.APR > b.APR
		case Custom:
			o = o.Normalize()
			high := o.First == OrderHighFirst
			if o.By == OrderByBalance {
				if a.balance != b.balance {
					return (a.balance > b.balance) == high
				}
				return a.APR > b.APR
			}
			if a.APR != b.APR {
				return (a.APR > b.APR) == high
			}
			return a.balance < b.balance
		default: // Avalanche (and extra money on a minimum-only plan)
			if a.APR != b.APR {
				return a.APR > b.APR
			}
			return a.balance < b.balance
		}
	})
	return open
}

// dueDate returns the payment date for a debt in a period. The first
// payment is the next due date on or after start; if the due day does not
// exist in a month (e.g. the 31st) the last day of that month is used.
func dueDate(start time.Time, period, dueDay int) time.Time {
	if dueDay < 1 {
		dueDay = 1 // not set
	}
	offset := period
	if start.Day() > dueDay {
		offset++
	}
	first := time.Date(start.Year(), start.Month()+time.Month(offset), 1, 0, 0, 0, 0, start.Location())
	last := first.AddDate(0, 1, -1).Day()
	if dueDay > last {
		dueDay = last
	}
	return time.Date(first.Year(), first.Month(), dueDay, 0, 0, 0, 0, start.Location())
}

// wholeUnlessClearing drops the cents from an extra payment when payments
// are rounded to whole dollars, unless it's the payment that clears the
// debt (which has to be exact). The cents stay unspent that month.
func wholeUnlessClearing(amt, balance Money, round bool) Money {
	if !round || amt >= balance {
		return amt
	}
	return amt / 100 * 100
}

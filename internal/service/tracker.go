package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/lee5i3/debt-reducer/internal/debt"
	"github.com/lee5i3/debt-reducer/internal/repository"
)

// PlanMonth is one month of the tracked plan: either history (marked paid or
// skipped) or projected from today's balances.
type PlanMonth struct {
	Month    time.Time
	Status   string     // "", debt.MonthPaid or debt.MonthSkipped
	Next     bool       // the next month to mark
	Edited   bool       // payment was changed for this month
	Extra    debt.Money // one-time payment added to this month (removable)
	CanUndo  bool       // the most recently marked month
	Paid     debt.Money
	Interest debt.Money
	Left     debt.Money // total still owed after the month
	Debts    []debt.MonthDebt
}

// PaysOff lists the debts paid off in this month.
func (m PlanMonth) PaysOff() []string {
	var names []string
	for _, d := range m.Debts {
		if d.Role == debt.RolePaidOff {
			names = append(names, d.Name)
		}
	}
	return names
}

// Upcoming reports whether the month isn't done yet (some of its debts
// may already be marked).
func (m PlanMonth) Upcoming() bool { return m.Status == "" }

// Marks counts the month's debts marked paid and skipped, out of all of them.
func (m PlanMonth) Marks() (paid, skipped, total int) {
	for _, d := range m.Debts {
		switch d.Status {
		case debt.MonthPaid:
			paid++
		case debt.MonthSkipped:
			skipped++
		}
	}
	return paid, skipped, len(m.Debts)
}

// TrackedPlan is the saved plan with its history and projection.
type TrackedPlan struct {
	Set      bool // false until the user sets up a plan
	Strategy debt.Strategy
	Order    debt.Order // for a custom plan
	// Primary names the debt paid off first, while it's active and still
	// owed ("" otherwise).
	Primary   string
	PrimaryID int64
	// Targets are the payoff targets of debts still owed.
	Targets       []PayoffTarget
	MonthlyBudget debt.Money
	MinimumTotal  debt.Money
	Extra         debt.Money // on top of the minimums (0 with a fixed total)
	FixedTotal    bool       // saved as a fixed monthly total (older plans, API)
	Start         time.Time
	StartTotal    debt.Money
	Owed          debt.Money // current total of all balances
	Months        []PlanMonth
	PaidSoFar     debt.Money
	PaidCount     int
	MarkedCount   int
	Changes       []debt.BudgetChange // scheduled monthly amounts after the next month
	// PromoMisses are promotional purchases the plan can't clear before
	// they expire (the monthly payment is too low).
	PromoMisses []debt.PromoMiss
	// PromoFix is the smallest whole-dollar amount that, added to every
	// month's payment, clears all of PromoMisses in time (0 when none).
	PromoFix debt.Money
	Error    string // why the projection couldn't be calculated
}

// Next returns the next month to mark, or nil when everything is paid.
func (p *TrackedPlan) Next() *PlanMonth {
	for i := range p.Months {
		if p.Months[i].Next {
			return &p.Months[i]
		}
	}
	return nil
}

// DebtFree is the last month of the plan (zero if there is none).
func (p *TrackedPlan) DebtFree() time.Time {
	if len(p.Months) == 0 {
		return time.Time{}
	}
	return p.Months[len(p.Months)-1].Month
}

// MonthsLeft counts the months not yet marked.
func (p *TrackedPlan) MonthsLeft() int { return len(p.Months) - p.MarkedCount }

// InterestPaid is the interest charged in the months already marked
// (paid or skipped).
func (p *TrackedPlan) InterestPaid() debt.Money {
	var total debt.Money
	for _, m := range p.Months {
		if !m.Upcoming() {
			total += m.Interest
		}
	}
	return total
}

// InterestAhead is the interest the rest of the plan is projected to cost.
func (p *TrackedPlan) InterestAhead() debt.Money {
	var total debt.Money
	for _, m := range p.Months {
		if m.Upcoming() {
			total += m.Interest
		}
	}
	return total
}

// Projection compares the plan with and without a simulated change.
type Projection struct {
	Next    time.Time // first month of both schedules
	Base    *debt.Plan
	Changed *debt.Plan
}

// PlanService manages the saved, tracked plan.
type PlanService interface {
	Tracked(ctx context.Context) (*TrackedPlan, error)
	// PreviewTarget is what a payoff target for a debt would do to the
	// plan, before it's saved (nil when the debt isn't in the plan).
	PreviewTarget(ctx context.Context, debtID int64, month time.Time) (*TargetPreview, error)
	// Setup saves the plan. A budget above 0 is a fixed monthly total;
	// otherwise the plan pays the minimums plus extra.
	Setup(ctx context.Context, s debt.Strategy, o debt.Order, budget, extra debt.Money, start time.Time) error
	// Mark marks every debt not marked yet in the next month paid or skipped.
	Mark(ctx context.Context, month time.Time, status string) error
	// MarkDebt marks one debt in the next month paid or skipped. The month
	// is done once every debt in it is marked.
	MarkDebt(ctx context.Context, month time.Time, debtID int64, status string) error
	// Undo takes back every mark in the latest marked month.
	Undo(ctx context.Context, month time.Time) error
	// UndoDebt takes back one debt's mark in the latest marked month.
	UndoDebt(ctx context.Context, month time.Time, debtID int64) error
	// SetOverride changes (or with nil resets) an upcoming month's payment.
	SetOverride(ctx context.Context, month time.Time, amount *debt.Money) error
	// BudgetFor is the planned payment for an upcoming month, not counting
	// any one-time payment added to it.
	BudgetFor(ctx context.Context, month time.Time) (debt.Money, error)
	// PlanFor is a month's amount from the plan setup (and any scheduled
	// change), before edits and one-time payments.
	PlanFor(ctx context.Context, month time.Time) (debt.Money, error)
	// SetAllocations sets (or with nil clears) what each account gets in an
	// upcoming month; it replaces any edited total for that month.
	SetAllocations(ctx context.Context, month time.Time, amounts map[int64]debt.Money) error
	// AddExtra adds a one-time payment to an upcoming month.
	AddExtra(ctx context.Context, month time.Time, amount debt.Money) error
	// RemoveExtra removes an upcoming month's one-time payment.
	RemoveExtra(ctx context.Context, month time.Time) error
	// RaiseMonthly adds amount to the monthly payment from month on. From
	// the next unpaid month it updates the plan setup; later, it is
	// scheduled so earlier months keep their amount. Marked months never change.
	RaiseMonthly(ctx context.Context, from time.Time, amount debt.Money) error
	// Remaining returns every debt with what's left on it, worked out from
	// its starting amount and the marked months.
	Remaining(ctx context.Context) (map[int64]debt.Debt, error)
	// Simulate projects the plan with extra money in some months.
	Simulate(ctx context.Context, extra func(i int) debt.Money) (*Projection, error)
}

type planService struct {
	debts    repository.DebtRepository
	settings repository.SettingsRepository
	months   repository.PlanRepository
	calc     *debt.Calculator
	now      func() time.Time
}

// NewPlanService is a dig constructor for PlanService.
func NewPlanService(debts repository.DebtRepository, settings repository.SettingsRepository, months repository.PlanRepository, calc *debt.Calculator) PlanService {
	return &planService{debts: debts, settings: settings, months: months, calc: calc, now: time.Now}
}

// FirstOfMonth returns midnight on the first day of t's month.
func FirstOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
}

// state is everything loaded from storage for one request.
type state struct {
	set       bool
	settings  debt.Settings
	active    []debt.Debt // balance above zero
	start     time.Time
	marked    []debt.MonthRecord  // months with every debt marked, oldest first
	partial   *debt.MonthRecord   // the next month, when some of its debts are marked
	history   [][]debt.MonthDebt  // per marked month, replayed from starting amounts
	remaining map[int64]debt.Debt // every debt with what's left
	overrides map[time.Time]debt.Money
	extras    map[time.Time]debt.Money
	allocs    map[time.Time]map[int64]debt.Money // edited months: per-account amounts
	changes   []debt.BudgetChange                // scheduled monthly amounts, earliest first
	next      time.Time                          // next month to mark
	roundUp   bool                               // pay whole dollars (Settings)
}

func (s *state) budget() debt.Money {
	if s.settings.MonthlyBudget > 0 {
		return s.settings.MonthlyBudget // a fixed total
	}
	return debt.MinimumTotal(s.active) + s.settings.Extra
}

// startTotal is what the active debts owed when the plan started: each
// debt's balance going into its first applied plan month, or what's left
// now if no month has touched it yet. Inactive debts don't count, so the
// progress bar only measures debts in the plan.
func (s *state) startTotal() debt.Money {
	first := map[int64]debt.Money{}
	for i, rows := range s.history {
		for _, r := range rows {
			d, ok := s.remaining[r.DebtID]
			if _, done := first[r.DebtID]; done || !ok || s.marked[i].Month.Before(FirstOfMonth(d.StartDate)) {
				continue
			}
			first[r.DebtID] = r.Before
		}
	}
	var total debt.Money
	for id, d := range s.remaining {
		if d.Inactive {
			continue
		}
		if b, ok := first[id]; ok {
			total += b
		} else {
			total += d.Balance
		}
	}
	return total
}

func (s *state) strategy() debt.Strategy {
	if s.settings.Strategy.Valid() {
		return s.settings.Strategy
	}
	return debt.Avalanche
}

// baseFor is the monthly amount for a month from the setup and any
// scheduled change, before edits and one-time payments.
func (s *state) baseFor(month time.Time) debt.Money {
	b := s.budget()
	for _, c := range s.changes {
		if !c.Month.After(month) {
			b = c.Amount
		}
	}
	return b
}

// budgetFor is the planned payment for a month, not counting a one-time payment.
func (s *state) budgetFor(month time.Time) debt.Money {
	if a, ok := s.allocs[month]; ok {
		var total debt.Money
		for _, v := range a {
			total += v
		}
		return total
	}
	if o, ok := s.overrides[month]; ok {
		return o
	}
	return s.baseFor(month)
}

// edited reports whether a month's payment was changed (total or per account).
func (s *state) edited(month time.Time) bool {
	_, o := s.overrides[month]
	_, a := s.allocs[month]
	return o || a
}

func (p *planService) load(ctx context.Context) (*state, error) {
	set, err := p.settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	all, err := p.debts.List(ctx)
	if err != nil {
		return nil, err
	}
	months, err := p.months.Months(ctx)
	if err != nil {
		return nil, err
	}
	changes, err := p.months.BudgetChanges(ctx)
	if err != nil {
		return nil, err
	}
	allocs, err := p.months.Allocations(ctx)
	if err != nil {
		return nil, err
	}
	st := &state{settings: set, changes: changes, allocs: allocs, overrides: map[time.Time]debt.Money{}, extras: map[time.Time]debt.Money{}}
	st.set = set.PlanStart != nil
	st.start = FirstOfMonth(p.now())
	if st.set {
		st.start = FirstOfMonth(*set.PlanStart)
	}
	for _, m := range months {
		if m.Marked() {
			st.marked = append(st.marked, m)
		}
		if m.Override != nil {
			st.overrides[m.Month] = *m.Override
		}
		if m.Extra != nil {
			st.extras[m.Month] = *m.Extra
		}
	}
	st.next = st.start.AddDate(0, len(st.marked), 0)
	for i := range months {
		if m := months[i]; !m.Marked() && len(m.Debts) > 0 && m.Month.Equal(st.next) {
			st.partial = &months[i]
		}
	}

	// What's left on each debt comes from its starting amount and the
	// marked months; only active debts with something left are in the plan.
	st.remaining, st.history = replay(all, st.marked)
	prefs, err := p.settings.Preferences(ctx)
	if err != nil {
		return nil, err
	}
	st.roundUp = prefs.RoundUp
	for _, d := range all {
		if r := st.remaining[d.ID]; r.Balance > 0 && !d.Inactive {
			// With round-up on, the plan pays each minimum in whole dollars
			// (the debt itself keeps its real minimum).
			if st.roundUp {
				r.MinimumPayment = debt.UpToDollar(r.MinimumPayment)
			}
			st.active = append(st.active, r)
		}
	}
	return st, nil
}

// project runs the calculator from today's balances, starting at the next
// month to mark, with edited months and any extra money applied.
func (p *planService) project(st *state, extra func(i int) debt.Money) (*debt.Plan, error) {
	if len(st.active) == 0 {
		return nil, nil
	}
	req := debt.PlanRequest{
		Debts:         st.active,
		MonthlyBudget: st.budget(),
		Strategy:      st.strategy(),
		Order:         st.settings.Order.Normalize(),
		First:         st.settings.Primary,
		StartDate:     st.next,
		RoundUp:       st.roundUp,
		Adjust: func(period int, _ debt.Money) debt.Money {
			month := st.next.AddDate(0, period, 0)
			b := st.budgetFor(month) + st.extras[month]
			if extra != nil {
				b += extra(period)
			}
			return b
		},
		Allocate: func(period int) map[int64]debt.Money {
			return st.allocs[st.next.AddDate(0, period, 0)]
		},
	}
	if st.partial == nil {
		return p.calc.Plan(req)
	}

	// Some of the next month's debts are marked: they get what was recorded
	// (nothing when skipped) and the rest what the plan gives them. A
	// skipped debt's money isn't paid elsewhere, so the month's total is
	// just the sum.
	planned, err := p.calc.Plan(req)
	if err != nil {
		return nil, err
	}
	// Debts marked paid keep what they were paid, and one marked skipped
	// gets nothing, its planned money dropped from the month. The rest of
	// the month's money goes to the debts not marked yet, by deadline and
	// strategy as usual. So if the plan changed since a debt was marked (a
	// target, a primary debt, a new strategy), what's been paid counts
	// against the month: nothing is lost and nothing is paid twice. The
	// unmarked debts always get at least their minimums.
	minimum := map[int64]debt.Money{}
	for _, d := range st.active {
		minimum[d.ID] = d.MinimumPayment
	}
	// The month's money: what the plan has for it (its amount, any edit or
	// one-time payment), not what the first run spent, which can leave cents
	// over when payments are rounded to dollars.
	planTotal := req.MonthlyBudget
	if req.Adjust != nil {
		planTotal = req.Adjust(0, req.MonthlyBudget)
	}
	var skipped, floor debt.Money
	setAmounts := map[int64]debt.Money{}
	fixed := map[int64]bool{}
	for k, v := range st.allocs[st.next] {
		setAmounts[k] = v
	}
	for _, pay := range planned.Schedule[0].Payments {
		row, ok := markedRow(st.partial, pay.DebtID)
		switch {
		case !ok:
			least := minimum[pay.DebtID]
			if v, set := setAmounts[pay.DebtID]; set {
				least = v
			}
			floor += min(least, pay.Amount)
		case row.Status == debt.MonthSkipped:
			skipped += pay.Amount
			setAmounts[pay.DebtID], fixed[pay.DebtID] = 0, true
		default:
			floor += row.Paid
			setAmounts[pay.DebtID], fixed[pay.DebtID] = row.Paid, true
		}
	}
	budget0 := max(planTotal-skipped, floor)
	marked := req
	marked.Adjust = func(period int, budget debt.Money) debt.Money {
		if period == 0 {
			return budget0
		}
		return req.Adjust(period, budget)
	}
	marked.Allocate = func(period int) map[int64]debt.Money {
		if period == 0 {
			return setAmounts
		}
		return req.Allocate(period)
	}
	marked.Fixed = func(period int) map[int64]bool {
		if period == 0 {
			return fixed
		}
		return nil
	}
	if planned, err = p.calc.Plan(marked); err != nil {
		return nil, err
	}
	first := map[int64]debt.Money{}
	var total debt.Money
	for _, pay := range planned.Schedule[0].Payments {
		amt := pay.Amount
		if row, ok := markedRow(st.partial, pay.DebtID); ok {
			amt = row.Paid
		}
		first[pay.DebtID] = amt
		total += amt
	}
	adjust, allocate := req.Adjust, req.Allocate
	req.Adjust = func(period int, budget debt.Money) debt.Money {
		if period == 0 {
			return total
		}
		return adjust(period, budget)
	}
	req.Allocate = func(period int) map[int64]debt.Money {
		if period == 0 {
			return first
		}
		return allocate(period)
	}
	return p.calc.Plan(req)
}

// PayoffTarget is a debt the user wants paid off by Month.
type PayoffTarget struct {
	DebtID int64
	Name   string
	Month  time.Time
}

// TargetPreview is what a payoff target would do, before it's saved. The
// monthly payment stays the same: the plan moves money to the debt.
type TargetPreview struct {
	Natural time.Time  // the month the plan pays it off without a target
	Month   time.Time  // the target month
	PaidOff time.Time  // when the plan with the target pays the debt off
	Fits    bool       // the plan meets it from the same monthly payment
	Pays    debt.Money // what the plan pays the debt next month with the target
	PaysNow debt.Money // ...and as the plan is now
	Saved   debt.Money // interest on this debt the target saves
	Left    debt.Money // still owed at the target when it doesn't fit
	Raise   debt.Money // whole dollars more each month that would meet it
}

// Shift is how much more the debt gets next month, which the other debts'
// extra gives up.
func (t TargetPreview) Shift() debt.Money { return max(t.Pays-t.PaysNow, 0) }

func (p *planService) PreviewTarget(ctx context.Context, debtID int64, month time.Time) (*TargetPreview, error) {
	st, err := p.load(ctx)
	if err != nil {
		return nil, err
	}
	// The plan as it would be without this debt's target, and with the
	// one being tried.
	withTarget := func(target *time.Time) (*state, bool) {
		s := *st
		s.active = make([]debt.Debt, len(st.active))
		found := false
		for i, d := range st.active {
			if d.ID == debtID {
				d.PayoffBy, found = target, true
			}
			s.active[i] = d
		}
		return &s, found
	}
	without, found := withTarget(nil)
	if !found {
		return nil, nil
	}
	now, err := p.project(without, nil)
	if err != nil || now == nil {
		return nil, err
	}
	pv := &TargetPreview{Natural: payoffMonth(now, debtID, st.next), Fits: true}
	if month.IsZero() {
		return pv, nil
	}
	month = time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.Local)
	pv.Month = month
	with, _ := withTarget(&month)
	plan, err := p.project(with, nil)
	if err != nil {
		return nil, err
	}
	pv.PaysNow, _ = firstPayment(now, debtID)
	pv.Pays, _ = firstPayment(plan, debtID)
	pv.Saved = max(debtInterest(now, debtID)-debtInterest(plan, debtID), 0)
	pv.PaidOff = payoffMonth(plan, debtID, st.next)
	var misses []debt.PromoMiss
	for _, m := range plan.PromoMisses {
		if m.Target && m.DebtID == debtID {
			pv.Fits, pv.Left = false, m.Left
			misses = append(misses, m)
		}
	}
	pv.Raise = p.raiseFor(with, misses, func(pl *debt.Plan) bool {
		for _, m := range pl.PromoMisses {
			if m.Target && m.DebtID == debtID {
				return false
			}
		}
		return true
	})
	return pv, nil
}

// payoffMonth is the month (counted from next) the plan pays a debt off.
func payoffMonth(plan *debt.Plan, debtID int64, next time.Time) time.Time {
	if plan == nil {
		return time.Time{}
	}
	for i, m := range plan.Schedule {
		for _, pay := range m.Payments {
			if pay.DebtID == debtID && pay.PaidOff {
				return next.AddDate(0, i, 0)
			}
		}
	}
	return time.Time{}
}

// firstPayment is what the plan pays a debt in its first month.
func firstPayment(plan *debt.Plan, debtID int64) (debt.Money, bool) {
	if plan == nil || len(plan.Schedule) == 0 {
		return 0, false
	}
	for _, pay := range plan.Schedule[0].Payments {
		if pay.DebtID == debtID {
			return pay.Amount, true
		}
	}
	return 0, false
}

// debtInterest is the interest a plan charges one debt.
func debtInterest(plan *debt.Plan, debtID int64) debt.Money {
	var total debt.Money
	if plan == nil {
		return 0
	}
	for _, m := range plan.Schedule {
		for _, pay := range m.Payments {
			if pay.DebtID == debtID {
				total += pay.Interest
			}
		}
	}
	return total
}

// promoFix finds the smallest whole-dollar amount that, paid on top of
// every month, leaves no promotional purchase owing when it expires. It
// reruns the plan with more each month (a binary search), so one raise of
// this size is enough, rather than an estimate that may fall short.
func (p *planService) promoFix(st *state, misses []debt.PromoMiss) debt.Money {
	return p.raiseFor(st, misses, func(plan *debt.Plan) bool { return len(plan.PromoMisses) == 0 })
}

// raiseFor finds the smallest whole-dollar raise of the monthly payment
// after which ok holds for the plan (0 when misses is empty or no raise
// does it).
func (p *planService) raiseFor(st *state, misses []debt.PromoMiss, ok func(*debt.Plan) bool) debt.Money {
	if len(misses) == 0 {
		return 0
	}
	// What saving Plan setup with a bigger extra does: the plan becomes the
	// minimums plus the current extra plus this much.
	extra := max(st.budget()-debt.MinimumTotal(st.active), 0)
	clears := func(dollars int64) bool {
		raised := *st
		raised.settings.MonthlyBudget = 0
		raised.settings.Extra = extra + debt.Money(dollars*100)
		plan, err := p.project(&raised, nil)
		return err == nil && plan != nil && ok(plan)
	}
	// Paying everything that's short on top of each month certainly clears it.
	var hi int64
	for _, m := range misses {
		hi += int64(m.Left+99) / 100
	}
	if !clears(hi) {
		return 0 // can't be fixed by paying more (a month set by hand, say)
	}
	lo := int64(0) // doesn't clear
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if clears(mid) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return debt.Money(hi * 100)
}

// markedRow is what a debt got in a month, if it was marked.
func markedRow(m *debt.MonthRecord, id int64) (debt.MonthDebt, bool) {
	if m == nil {
		return debt.MonthDebt{}, false
	}
	for _, r := range m.Debts {
		if r.DebtID == id && r.Marked() {
			return r, true
		}
	}
	return debt.MonthDebt{}, false
}

// withMarks puts the recorded rows of a month's marked debts in place of
// their planned rows. A debt marked earlier that's no longer in the plan
// (made inactive since) keeps its row at the end.
func withMarks(rows []debt.MonthDebt, m *debt.MonthRecord) []debt.MonthDebt {
	if m == nil {
		return rows
	}
	out := make([]debt.MonthDebt, 0, len(rows))
	seen := map[int64]bool{}
	for _, r := range rows {
		if rec, ok := markedRow(m, r.DebtID); ok {
			r = rec
		}
		seen[r.DebtID] = true
		out = append(out, r)
	}
	for _, r := range m.Debts {
		if !seen[r.DebtID] && r.Marked() {
			out = append(out, r)
		}
	}
	return out
}

// monthDebts turns one projected period into per-debt rows.
func monthDebts(m debt.Month, mins map[int64]debt.Money) []debt.MonthDebt {
	out := make([]debt.MonthDebt, 0, len(m.Payments))
	for _, pay := range m.Payments {
		role := debt.RoleMinimum
		switch {
		case pay.PaidOff:
			role = debt.RolePaidOff
		case pay.Amount > mins[pay.DebtID]:
			role = debt.RoleExtra
		}
		out = append(out, debt.MonthDebt{
			DebtID:   pay.DebtID,
			Name:     pay.Debt,
			Before:   pay.Remaining + pay.Amount - pay.Interest,
			Interest: pay.Interest,
			Paid:     pay.Amount,
			Minimum:  min(mins[pay.DebtID], pay.Amount),
			Left:     pay.Remaining,
			Role:     role,
		})
	}
	return out
}

func minimums(debts []debt.Debt) map[int64]debt.Money {
	m := make(map[int64]debt.Money, len(debts))
	for _, d := range debts {
		m[d.ID] = d.MinimumPayment
	}
	return m
}

func (p *planService) Tracked(ctx context.Context) (*TrackedPlan, error) {
	st, err := p.load(ctx)
	if err != nil {
		return nil, err
	}
	tp := &TrackedPlan{
		Set:           st.set,
		Strategy:      st.strategy(),
		Order:         st.settings.Order.Normalize(),
		MonthlyBudget: st.budget(),
		MinimumTotal:  debt.MinimumTotal(st.active),
		Extra:         st.settings.Extra,
		FixedTotal:    st.settings.MonthlyBudget > 0,
		Start:         st.start,
		StartTotal:    st.startTotal(),
		MarkedCount:   len(st.marked),
	}
	for _, c := range st.changes {
		if c.Month.After(st.next) {
			tp.Changes = append(tp.Changes, c)
		}
	}
	for _, d := range st.active {
		tp.Owed += d.Balance
		if d.ID == st.settings.Primary && d.Balance > 0 {
			tp.Primary, tp.PrimaryID = d.Name, d.ID
		}
		if d.PayoffBy != nil && d.Balance > 0 {
			tp.Targets = append(tp.Targets, PayoffTarget{DebtID: d.ID, Name: d.Name, Month: *d.PayoffBy})
		}
	}
	if tp.StartTotal == 0 {
		tp.StartTotal = tp.Owed
	}

	for i, m := range st.marked {
		var left, paid, interest debt.Money
		for _, d := range st.history[i] {
			left += d.Left
			paid += d.Paid
			interest += d.Interest
		}
		tp.Months = append(tp.Months, PlanMonth{
			Month: m.Month, Status: m.Status, Edited: st.edited(m.Month), Extra: st.extras[m.Month], CanUndo: i == len(st.marked)-1 && st.partial == nil,
			Paid: paid, Interest: interest, Left: left, Debts: st.history[i],
		})
		m.Paid = paid
		if m.Status == debt.MonthPaid {
			tp.PaidSoFar += m.Paid
			tp.PaidCount++
		}
	}

	plan, err := p.project(st, nil)
	if err != nil {
		tp.Error = err.Error()
		return tp, nil
	}
	if plan == nil {
		return tp, nil
	}
	tp.PromoMisses = plan.PromoMisses
	tp.PromoFix = p.promoFix(st, plan.PromoMisses)
	mins := minimums(st.active)
	for i, m := range plan.Schedule {
		month := st.next.AddDate(0, i, 0)
		pm := PlanMonth{
			Month: month, Next: i == 0, Edited: st.edited(month), Extra: st.extras[month],
			Paid: m.TotalPaid, Interest: m.TotalInterest, Left: m.RemainingBalance,
			Debts: monthDebts(m, mins),
		}
		if i == 0 && st.partial != nil {
			pm.Debts = withMarks(pm.Debts, st.partial)
			pm.CanUndo = true
		}
		tp.Months = append(tp.Months, pm)
	}
	return tp, nil
}

func (p *planService) Setup(ctx context.Context, s debt.Strategy, o debt.Order, budget, extra debt.Money, start time.Time) error {
	if !s.Valid() {
		return invalid(fmt.Errorf("unknown strategy %q", s))
	}
	st, err := p.load(ctx)
	if err != nil {
		return err
	}
	if min := debt.MinimumTotal(st.active); s != debt.MinimumOnly && budget > 0 && budget < min {
		return invalid(fmt.Errorf("the monthly amount must cover your minimums (%s)", min))
	}
	if budget < 0 || extra < 0 {
		return invalid(errors.New("the monthly amount can't be negative"))
	}
	if budget > 0 {
		extra = 0
	}
	cur := st.settings
	if (budget != cur.MonthlyBudget || extra != cur.Extra) && len(st.changes) > 0 {
		// A new monthly amount in setup replaces any scheduled changes.
		if err := p.months.SetBudgetChanges(ctx, nil); err != nil {
			return err
		}
	}
	cur.Strategy, cur.Order, cur.MonthlyBudget, cur.Extra = s, o.Normalize(), budget, extra
	if err := p.settings.Save(ctx, cur); err != nil {
		return err
	}
	// The first month can only change before any month is marked.
	if len(st.marked) > 0 && st.set {
		return nil
	}
	var owed debt.Money
	for _, d := range st.active {
		owed += d.Balance
	}
	return p.settings.SavePlanStart(ctx, FirstOfMonth(start), owed)
}

func (p *planService) Mark(ctx context.Context, month time.Time, status string) error {
	return p.mark(ctx, month, status, nil)
}

func (p *planService) MarkDebt(ctx context.Context, month time.Time, debtID int64, status string) error {
	return p.mark(ctx, month, status, &debtID)
}

// mark marks one debt (or with only nil, every debt not marked yet) of the
// next month paid or skipped. A paid debt keeps what the plan gave it; a
// skipped one gets only its interest, and its money isn't paid elsewhere.
// Once every debt in the month is marked the month is done and the next
// one opens.
func (p *planService) mark(ctx context.Context, month time.Time, status string, only *int64) error {
	if status != debt.MonthPaid && status != debt.MonthSkipped {
		return invalid(fmt.Errorf("unknown status %q", status))
	}
	st, err := p.load(ctx)
	if err != nil {
		return err
	}
	if !st.set {
		return invalid(errors.New("set up your plan first"))
	}
	month = FirstOfMonth(month)
	if !month.Equal(st.next) {
		return invalid(fmt.Errorf("mark %s first", st.next.Format("January 2006")))
	}
	if len(st.active) == 0 {
		return invalid(errors.New("there's nothing left to pay"))
	}
	rows, err := p.monthRows(st, status)
	if err != nil {
		return err
	}

	found := false
	for i := range rows {
		r := &rows[i]
		if only != nil && r.DebtID != *only {
			continue
		}
		if r.Marked() {
			if only != nil {
				return invalid(fmt.Errorf("%s is already marked for %s", r.Name, month.Format("January 2006")))
			}
			continue
		}
		found = true
		r.Status = status
		if status == debt.MonthSkipped {
			r.Paid, r.Minimum, r.Left, r.Role = 0, 0, r.Before+r.Interest, debt.RoleSkipped
		}
	}
	if only != nil && !found {
		return invalid(errors.New("that debt isn't in this month's plan"))
	}
	return p.months.Record(ctx, monthRecord(month, rows))
}

// monthRows are the next month's rows: recorded for debts already marked,
// planned for the rest. Skipping doesn't need the plan, so when it can't be
// worked out (payments don't cover interest, say) skipping still works.
func (p *planService) monthRows(st *state, status string) ([]debt.MonthDebt, error) {
	plan, err := p.project(st, nil)
	if err == nil {
		return withMarks(monthDebts(plan.Schedule[0], minimums(st.active)), st.partial), nil
	}
	if status != debt.MonthSkipped {
		return nil, err
	}
	rows := make([]debt.MonthDebt, 0, len(st.active))
	for _, d := range st.active {
		interest := debt.MonthlyInterest(d.Balance, d.APR)
		rows = append(rows, debt.MonthDebt{DebtID: d.ID, Name: d.Name, Before: d.Balance, Interest: interest, Left: d.Balance + interest})
	}
	return withMarks(rows, st.partial), nil
}

// monthRecord stores a month's marked rows. Once every row is marked the
// month is done: paid if anything was paid, else skipped.
func monthRecord(month time.Time, rows []debt.MonthDebt) debt.MonthRecord {
	rec := debt.MonthRecord{Month: month}
	done, paid := true, false
	for _, r := range rows {
		if !r.Marked() {
			done = false
			continue
		}
		rec.Debts = append(rec.Debts, r)
		rec.Paid += r.Paid
		rec.Interest += r.Interest
		paid = paid || r.Status == debt.MonthPaid
	}
	switch {
	case done && paid:
		rec.Status = debt.MonthPaid
	case done:
		rec.Status = debt.MonthSkipped
	}
	return rec
}

// latest is the month whose marks can be taken back: the next month while
// some of its debts are marked, else the last month that was finished.
func (st *state) latest() *debt.MonthRecord {
	if st.partial != nil {
		return st.partial
	}
	if len(st.marked) > 0 {
		return &st.marked[len(st.marked)-1]
	}
	return nil
}

func (p *planService) Undo(ctx context.Context, month time.Time) error {
	st, err := p.load(ctx)
	if err != nil {
		return err
	}
	if m := st.latest(); m == nil || !m.Month.Equal(FirstOfMonth(month)) {
		return invalid(errors.New("only the most recently marked month can be undone"))
	}
	return p.months.Undo(ctx, FirstOfMonth(month))
}

// UndoDebt takes back one debt's mark in the latest marked month. A month
// that was done opens again, so the months after it go back to planned.
func (p *planService) UndoDebt(ctx context.Context, month time.Time, debtID int64) error {
	st, err := p.load(ctx)
	if err != nil {
		return err
	}
	month = FirstOfMonth(month)
	m := st.latest()
	if m == nil || !m.Month.Equal(month) {
		return invalid(errors.New("only the most recently marked month can be changed"))
	}
	var rows []debt.MonthDebt
	for _, r := range m.Debts {
		if r.DebtID != debtID {
			rows = append(rows, r)
		}
	}
	if len(rows) == len(m.Debts) {
		return invalid(errors.New("that debt isn't marked"))
	}
	if len(rows) == 0 {
		return p.months.Undo(ctx, month)
	}
	rec := monthRecord(month, rows)
	rec.Status = "" // at least one debt is to mark again
	return p.months.Record(ctx, rec)
}

func (p *planService) SetOverride(ctx context.Context, month time.Time, amount *debt.Money) error {
	st, err := p.load(ctx)
	if err != nil {
		return err
	}
	month = FirstOfMonth(month)
	if month.Before(st.next) {
		return invalid(errors.New("that month is already marked"))
	}
	if amount != nil && *amount < 0 {
		return invalid(errors.New("the payment can't be negative"))
	}
	return p.months.SetOverride(ctx, month, amount)
}

func (p *planService) PlanFor(ctx context.Context, month time.Time) (debt.Money, error) {
	st, err := p.load(ctx)
	if err != nil {
		return 0, err
	}
	return st.baseFor(FirstOfMonth(month)), nil
}

func (p *planService) BudgetFor(ctx context.Context, month time.Time) (debt.Money, error) {
	st, err := p.load(ctx)
	if err != nil {
		return 0, err
	}
	return st.budgetFor(FirstOfMonth(month)), nil
}

func (p *planService) Simulate(ctx context.Context, extra func(i int) debt.Money) (*Projection, error) {
	st, err := p.load(ctx)
	if err != nil {
		return nil, err
	}
	base, err := p.project(st, nil)
	if err != nil {
		return nil, err
	}
	changed, err := p.project(st, extra)
	if err != nil {
		return nil, err
	}
	return &Projection{Next: st.next, Base: base, Changed: changed}, nil
}

func (p *planService) AddExtra(ctx context.Context, month time.Time, amount debt.Money) error {
	st, err := p.load(ctx)
	if err != nil {
		return err
	}
	month = FirstOfMonth(month)
	if month.Before(st.next) {
		return invalid(errors.New("that month is already marked"))
	}
	if amount <= 0 {
		return invalid(errors.New("the one-time payment must be above $0"))
	}
	total := st.extras[month] + amount
	return p.months.SetExtra(ctx, month, &total)
}

func (p *planService) RemoveExtra(ctx context.Context, month time.Time) error {
	st, err := p.load(ctx)
	if err != nil {
		return err
	}
	month = FirstOfMonth(month)
	if month.Before(st.next) {
		return invalid(errors.New("that month is already marked"))
	}
	return p.months.SetExtra(ctx, month, nil)
}

func (p *planService) RaiseMonthly(ctx context.Context, from time.Time, amount debt.Money) error {
	st, err := p.load(ctx)
	if err != nil {
		return err
	}
	if !st.set {
		return invalid(errors.New("set up your plan first"))
	}
	if amount <= 0 {
		return invalid(errors.New("the extra must be above $0"))
	}
	from = FirstOfMonth(from)
	if from.Before(st.next) {
		from = st.next // marked months never change
	}
	// Scheduled changes on or after the start go up too; earlier ones stay,
	// including ones already in effect (they set the amount up to now).
	changes := make([]debt.BudgetChange, 0, len(st.changes)+1)
	reached := false // a change before from already sets the amount there
	for _, c := range st.changes {
		if !c.Month.Before(from) {
			c.Amount += amount
		} else {
			reached = true
		}
		changes = append(changes, c)
	}
	if from.Equal(st.next) && !reached && !hasChange(changes, from) {
		// From the next unpaid month with nothing scheduled before it:
		// this is the plan's monthly amount now.
		cur := st.settings
		if cur.MonthlyBudget > 0 {
			cur.MonthlyBudget = st.baseFor(st.next) + amount
		} else {
			cur.Extra += amount
		}
		if err := p.settings.Save(ctx, cur); err != nil {
			return err
		}
	} else if !hasChange(changes, from) {
		changes = append(changes, debt.BudgetChange{Month: from, Amount: st.baseFor(from) + amount})
		sort.Slice(changes, func(i, j int) bool { return changes[i].Month.Before(changes[j].Month) })
	}
	return p.months.SetBudgetChanges(ctx, changes)
}

func hasChange(changes []debt.BudgetChange, month time.Time) bool {
	for _, c := range changes {
		if c.Month.Equal(month) {
			return true
		}
	}
	return false
}

func (p *planService) SetAllocations(ctx context.Context, month time.Time, amounts map[int64]debt.Money) error {
	st, err := p.load(ctx)
	if err != nil {
		return err
	}
	month = FirstOfMonth(month)
	if month.Before(st.next) {
		return invalid(errors.New("that month is already marked"))
	}
	for _, v := range amounts {
		if v < 0 {
			return invalid(errors.New("payments can't be negative"))
		}
	}
	if _, ok := st.overrides[month]; ok {
		if err := p.months.SetOverride(ctx, month, nil); err != nil {
			return err
		}
	}
	if len(amounts) == 0 {
		amounts = nil
	}
	return p.months.SetAllocations(ctx, month, amounts)
}

func (p *planService) Remaining(ctx context.Context) (map[int64]debt.Debt, error) {
	st, err := p.load(ctx)
	if err != nil {
		return nil, err
	}
	if st.partial == nil {
		return st.remaining, nil
	}
	// Debts already marked in the month under way count too.
	all, err := p.debts.List(ctx)
	if err != nil {
		return nil, err
	}
	left, _ := replay(all, append(append([]debt.MonthRecord(nil), st.marked...), *st.partial))
	return left, nil
}

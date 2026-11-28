package pages

import (
	"fmt"
	"github.com/lee5i3/debt-reducer/web/views/components"
	"net/url"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/lee5i3/debt-reducer/internal/debt"
	"github.com/lee5i3/debt-reducer/internal/service"
)

// PlanData is the view model for the tracked plan page and its dialogs.
type PlanData struct {
	ExpandCurrent bool // open the current month by default
	Shell         components.Shell
	Plan          *service.TrackedPlan
	Rows          []service.PlanMonth // months shown
	Hidden        int                 // months not shown until "Show all"
	ShowAll       bool
	Notice        string
	Error         string

	// Dialog is the popup shown over the plan: "", "setup" or "edit".
	Dialog string
	Setup  SetupForm
	Edit   EditForm
}

// SetupForm is the plan setup form (inline before setup, a popup after).
type SetupForm struct {
	Strategy debt.Strategy
	Order    debt.Order
	Pay      string // "min" (just the minimums) or "extra" (minimums plus Extra)
	Extra    string // amount on top of the minimums, as typed
	Note     string // shown above the choice, e.g. an old fixed total below the minimums
	Start    string // YYYY-MM
	Locked   bool   // first month can't change once a month is marked
	Months   []Option
	MinTotal debt.Money
	Error    string
	Fix      *PromoFix // opened from a promo warning: what to change
}

// EditForm edits one upcoming month's payment.
type EditForm struct {
	Month   time.Time
	Planned debt.Money
	Plan    debt.Money // the month's amount from plan setup, before edits
	Rows    []EditRow  // what each account gets this month
	Edited  bool
	Extra   debt.Money // one-time payment also in this month
	Error   string
}

// EditRow is one account in the edit-payment dialog.
type EditRow struct {
	DebtID    int64
	Name      string
	Minimum   debt.Money // this month's minimum (capped at what's owed)
	WithExtra bool       // "Min + extra" chosen
	Extra     string     // extra on top of the minimum, as typed
	Error     string
}

// rowTotal is the payment a row adds up to (minimum plus a valid extra).
func (r EditRow) rowTotal() debt.Money {
	if !r.WithExtra {
		return r.Minimum
	}
	x, err := debt.ParseDollars(r.Extra)
	if err != nil || x < 0 {
		return r.Minimum
	}
	return r.Minimum + x
}

// MinTotal is the sum of the accounts' minimums.
func (e EditForm) MinTotal() debt.Money {
	var t debt.Money
	for _, r := range e.Rows {
		t += r.Minimum
	}
	return t
}

// ExtraTotal is what's chosen on top of the minimums.
func (e EditForm) ExtraTotal() debt.Money { return e.Total() - e.MinTotal() }

// PlanStatus compares the total with the plan: a CSS class and a sentence.
func (e EditForm) PlanStatus() (class, text string) {
	total, plan := e.Total(), e.Plan
	switch {
	case total == plan:
		return "is-match", "Matches your " + plan.String() + " plan."
	case total > plan:
		return "is-more", (total - plan).String() + " more than your " + plan.String() + " plan."
	default:
		return "is-less", (plan - total).String() + " less than your " + plan.String() + " plan."
	}
}

func planStatusClass(e EditForm) string { c, _ := e.PlanStatus(); return c }
func planStatusText(e EditForm) string  { _, t := e.PlanStatus(); return t }

// Total is what the edited month adds up to.
func (e EditForm) Total() debt.Money {
	var t debt.Money
	for _, r := range e.Rows {
		t += r.rowTotal()
	}
	return t
}

func choiceName(r EditRow) string { return fmt.Sprintf("choice_%d", r.DebtID) }
func extraName(r EditRow) string  { return fmt.Sprintf("extra_%d", r.DebtID) }

// Option is one <option> in a select.
type Option struct {
	Value string
	Label string
}

// SimData is the view model for the Simulate page.
type SimData struct {
	Shell       components.Shell
	Set         bool   // plan is set up, so changes can be added to it
	Empty       bool   // no debts to simulate
	Mode        string // "one" or "monthly"
	Amount      string
	Month       string // index into Months
	Months      []Option
	Note        string
	Tip         string
	Base        SimSummary
	Changed     SimSummary
	Saved       debt.Money
	Sooner      int
	Rows        []SimRow
	Allocs      []SimAlloc // one-time payment: which accounts it goes to
	AllocAmount debt.Money
	AllocMonth  time.Time
	Total       int
	ShowAll     bool
	Error       string
}

// SimSummary is the headline of one schedule.
type SimSummary struct {
	DebtFree time.Time
	Months   int
	Interest debt.Money
}

// SimAlloc is where part of a one-time payment goes.
type SimAlloc struct {
	Name    string
	Amount  debt.Money // extra this account gets that month
	PaysOff bool       // the payment clears it
	Left    debt.Money // balance after that month
}

// SimRow is one month of the simulated schedule.
type SimRow struct {
	Month    time.Time
	Note     string
	Paid     debt.Money
	Interest debt.Money
	Left     debt.Money
	BaseLeft debt.Money
	Applies  bool
	// Payoffs are the debts paid off this month with the change.
	Payoffs []SimPayoff
	// BasePayoffs name the debts the current plan pays off this month.
	BasePayoffs []string
}

// SimPayoff is a debt paid off in a simulated month. Sooner is how many
// months before the current plan that is (negative: later).
type SimPayoff struct {
	Name   string
	Sooner int
}

// Diff says how the payoff moved, e.g. "3 months sooner" or "same month".
func (p SimPayoff) Diff() string {
	switch {
	case p.Sooner > 0:
		return fmt.Sprintf("%d %s sooner", p.Sooner, plural(p.Sooner, "month", "months"))
	case p.Sooner < 0:
		return fmt.Sprintf("%d %s later", -p.Sooner, plural(-p.Sooner, "month", "months"))
	}
	return "same month"
}

func monthShort(t time.Time) string { return t.Format("Jan 2006") }
func monthLong(t time.Time) string  { return t.Format("January 2006") }

// MonthParam formats a month for URLs and form values (YYYY-MM).
func MonthParam(t time.Time) string { return t.Format("2006-01") }

func planMonthURL(t time.Time, action string) templ.SafeURL {
	return templ.SafeURL(fmt.Sprintf("/plan/months/%s/%s", MonthParam(t), action))
}

func strategyText(s debt.Strategy, o debt.Order) string {
	switch s {
	case debt.Snowball:
		return "Snowball (smallest balance first)"
	case debt.MinimumOnly:
		return "Minimum (payments only)"
	case debt.Custom:
		return "Custom (" + o.Describe() + ")"
	default:
		return "Avalanche (highest interest first)"
	}
}

// typeName is the plan type as shown in the Type dropdown.
func typeName(s debt.Strategy) string {
	switch s {
	case debt.MinimumOnly:
		return "Minimum"
	default:
		return s.Label()
	}
}

// monthDetail is the small line under a month's name.
func monthDetail(m service.PlanMonth, today time.Time) string {
	paid, skipped, total := m.Marks()
	switch {
	case m.Upcoming() && paid+skipped > 0:
		return fmt.Sprintf("%d of %d marked", paid+skipped, total)
	case !m.Upcoming() && paid > 0 && skipped > 0:
		return fmt.Sprintf("%d paid · %d skipped", paid, skipped)
	case m.Status == debt.MonthSkipped:
		return "Skipped: interest added, nothing paid"
	case m.Extra > 0:
		return "Includes " + m.Extra.String() + " one-time payment"
	case m.Edited && m.Upcoming():
		return "Edited payment"
	case len(m.PaysOff()) > 0:
		return "Pays off " + strings.Join(m.PaysOff(), ", ")
	case m.Next && !m.Month.After(today):
		return "Due now"
	case m.Next:
		return "Next to pay"
	}
	return ""
}

// mixed reports whether a finished month had debts both paid and skipped.
func mixed(m service.PlanMonth) bool {
	paid, skipped, _ := m.Marks()
	return paid > 0 && skipped > 0
}

// marked counts the debts marked so far in a month.
func marked(m service.PlanMonth) int {
	paid, skipped, _ := m.Marks()
	return paid + skipped
}

func statusText(m service.PlanMonth) string {
	switch {
	case m.Status == debt.MonthPaid && mixed(m):
		return "Done"
	case m.Status == debt.MonthPaid:
		return "Paid"
	case m.Status == debt.MonthSkipped:
		return "Skipped"
	case m.Next && marked(m) > 0:
		_, _, total := m.Marks()
		return fmt.Sprintf("Current · %d/%d", marked(m), total)
	case m.Next:
		return "Current"
	case m.Edited:
		return "Edited"
	}
	return "Upcoming"
}

// undoLabel is the month menu's item that takes back its marks.
func undoLabel(m service.PlanMonth) string {
	switch {
	case m.Upcoming() || mixed(m):
		return "Remove marks"
	case m.Status == debt.MonthSkipped:
		return "Remove Skip"
	}
	return "Remove Paid"
}

// debtMenus reports whether a month's debts get their own Paid/Skip menu:
// the month under way, and the last month done (to take marks back).
func debtMenus(m service.PlanMonth) bool { return m.Next || m.CanUndo }

// debtStatusText is the label on a debt's pill in a month.
func debtStatusText(x debt.MonthDebt) string {
	switch x.Status {
	case debt.MonthPaid:
		return "Paid"
	case debt.MonthSkipped:
		return "Skipped"
	}
	return "Mark"
}

func debtStatusClass(x debt.MonthDebt) string {
	switch x.Status {
	case debt.MonthPaid:
		return "is-paid"
	case debt.MonthSkipped:
		return "is-skipped"
	}
	return "is-mark"
}

func planDebtURL(t time.Time, id int64, action string) templ.SafeURL {
	return templ.SafeURL(fmt.Sprintf("/plan/months/%s/debts/%d/%s", MonthParam(t), id, action))
}

func statusClass(m service.PlanMonth) string {
	switch {
	case m.Status == debt.MonthPaid:
		return "is-paid"
	case m.Status == debt.MonthSkipped:
		return "is-skipped"
	case m.Next:
		return "is-next"
	}
	return "is-upcoming"
}

func roleClass(role string) string {
	switch role {
	case debt.RolePaidOff:
		return "is-paid"
	case debt.RoleExtra:
		return "is-extra"
	case debt.RoleSkipped:
		return "is-skipped"
	}
	return "is-min"
}

func moneyOrDash(m debt.Money, skipped bool) string {
	if skipped {
		return "—"
	}
	return m.String()
}

func progressPercent(p *service.TrackedPlan) int {
	if p.StartTotal <= 0 {
		return 0
	}
	pct := int(float64(p.StartTotal-p.Owed) / float64(p.StartTotal) * 100)
	return max(0, min(100, pct))
}

func widthPercent(pct int) templ.SafeCSS {
	return templ.SafeCSS(fmt.Sprintf("width:%d%%", pct))
}

func simTabURL(mode string) templ.SafeURL { return templ.SafeURL("/simulate?mode=" + mode) }

// simAllURL repeats the current simulation with every month shown.
func simAllURL(d SimData) templ.SafeURL {
	q := url.Values{"all": {"1"}, "mode": {d.Mode}, "amount": {d.Amount}, "month": {d.Month}}
	return templ.SafeURL("/simulate?" + q.Encode())
}

func today() time.Time { return service.FirstOfMonth(time.Now()) }

// minimumPart is what a debt row shows as its payment: the minimum when
// there's extra on top (the extra gets its own line), otherwise all of it.
func minimumPart(x debt.MonthDebt) debt.Money {
	if x.Extra() > 0 {
		return x.Minimum
	}
	return x.Paid
}

// baseRole is the debt row's label once the extra has its own line:
// "Minimum + extra" becomes "Minimum"; Paid off and Skipped stay.
func baseRole(x debt.MonthDebt) string {
	if x.Role == debt.RoleExtra && x.Extra() > 0 {
		return debt.RoleMinimum
	}
	return x.Role
}

// paymentsText is "1 payment" or "3 payments".
func paymentsText(n int) string {
	if n == 1 {
		return "1 payment"
	}
	return fmt.Sprintf("%d payments", n)
}

// promoPercent is how much of a purchase the plan pays before it ends.
func promoPercent(m debt.PromoMiss) int {
	if m.Owed <= 0 {
		return 0
	}
	return max(0, min(100, int(m.PaidInTime()*100/m.Owed)))
}

// wholeDollars drops ".00" from a whole-dollar amount, e.g. "$109".
func wholeDollars(m debt.Money) string { return strings.TrimSuffix(m.String(), ".00") }

// inputDollars is an amount as typed in a money box, e.g. "1,234.56".
func inputDollars(m debt.Money) string { return strings.TrimPrefix(m.String(), "$") }

// PromoFix is what Plan setup suggests when opened from a promo warning:
// Add more each month clears the purchases in Misses before they expire,
// making the extra NewExtra and the monthly payment NewTotal.
type PromoFix struct {
	Misses   []debt.PromoMiss
	Add      debt.Money
	NewExtra debt.Money
	NewTotal debt.Money
}

// NewPromoFix suggests raising the extra (what's paid on top of the
// minimums now) by add, the amount the plan worked out clears every short
// purchase. Without one (0), it falls back to each purchase's estimate.
func NewPromoFix(misses []debt.PromoMiss, add, extra, minTotal debt.Money) *PromoFix {
	if len(misses) == 0 {
		return nil
	}
	f := &PromoFix{Misses: misses, Add: add}
	if f.Add <= 0 {
		for _, m := range misses {
			f.Add += m.PerMonth()
		}
	}
	f.NewExtra = max(extra, 0) + f.Add
	f.NewTotal = minTotal + f.NewExtra
	return f
}

// Names lists the accounts, e.g. "Home Depot" or "Home Depot and Lowe's".
func (f PromoFix) Names() string {
	var names []string
	seen := map[string]bool{}
	for _, m := range f.Misses {
		if !seen[m.Debt] {
			seen[m.Debt] = true
			names = append(names, m.Debt)
		}
	}
	if len(names) <= 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// Detail says what's short: one purchase, or each of several.
func (f PromoFix) Detail() string {
	if len(f.Misses) == 1 {
		m := f.Misses[0]
		if m.Target {
			return "Your target is " + monthShort(m.Ends) + " and " + m.Left.String() + " would still be owed then."
		}
		return "Its promotion ends " + date(m.Ends) + " with " + m.Left.String() + " still owed."
	}
	parts := make([]string, len(f.Misses))
	for i, m := range f.Misses {
		if m.Target {
			parts[i] = fmt.Sprintf("%s: %s owed at its %s target", m.Debt, m.Left, monthShort(m.Ends))
			continue
		}
		parts[i] = fmt.Sprintf("%s: %s owed when it ends %s", m.Debt, m.Left, date(m.Ends))
	}
	return strings.Join(parts, "; ") + "."
}

// fixText says how much more each month clears the purchase: the plan's
// worked-out amount (fix, which covers every short purchase), or an
// estimate when there's none.
func fixText(m debt.PromoMiss, fix debt.Money, count int) string {
	switch {
	case fix > 0 && count > 1:
		return wholeDollars(fix) + "/mo more clears them all"
	case fix > 0:
		return wholeDollars(fix) + "/mo more clears it"
	}
	return "about " + wholeDollars(m.PerMonth()) + "/mo more clears it"
}

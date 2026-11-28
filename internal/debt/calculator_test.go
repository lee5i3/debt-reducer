package debt

import (
	"errors"
	"testing"
	"time"
)

var start = time.Date(2026, time.November, 21, 0, 0, 0, 0, time.Local)

func sampleDebts() []Debt {
	return []Debt{
		{Name: "Car", Balance: FromDollars(8000), APR: 6.5, MinimumPayment: FromDollars(250), DueDay: 5},
		{Name: "Visa", Balance: FromDollars(4500), APR: 24.99, MinimumPayment: FromDollars(120), DueDay: 15},
		{Name: "Store Card", Balance: FromDollars(900), APR: 18, MinimumPayment: FromDollars(35), DueDay: 28},
	}
}

func TestPlanPaysEverythingOff(t *testing.T) {
	calc := NewCalculator()
	for _, s := range Strategies {
		p, err := calc.Plan(PlanRequest{Debts: sampleDebts(), MonthlyBudget: FromDollars(800), Strategy: s, StartDate: start})
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		last := p.Schedule[len(p.Schedule)-1]
		if last.RemainingBalance != 0 {
			t.Errorf("%s: remaining balance %s, want 0", s, last.RemainingBalance)
		}
		if !last.EndDate.Equal(p.DebtFreeDate) {
			t.Errorf("%s: last period ends %s, debt free %s", s, last.EndDate, p.DebtFreeDate)
		}
		if first := p.Schedule[0]; first.Date.Before(start) {
			t.Errorf("%s: first payment %s is before start %s", s, first.Date, start)
		}
		if got, want := p.TotalPaid, p.StartingBalance+p.TotalInterest; got != want {
			t.Errorf("%s: total paid %s, want principal+interest %s", s, got, want)
		}
		for _, m := range p.Schedule {
			if m.TotalPaid > p.MonthlyBudget {
				t.Errorf("%s: month %d paid %s, over budget %s", s, m.Number, m.TotalPaid, p.MonthlyBudget)
			}
		}
	}
}

func TestAvalancheBeatsSnowballOnInterest(t *testing.T) {
	plans, err := NewCalculator().Compare(PlanRequest{Debts: sampleDebts(), MonthlyBudget: FromDollars(800), StartDate: start})
	if err != nil {
		t.Fatal(err)
	}
	byStrategy := map[Strategy]*Plan{}
	for _, p := range plans {
		byStrategy[p.Strategy] = p
	}
	av, sb, min := byStrategy[Avalanche], byStrategy[Snowball], byStrategy[MinimumOnly]
	if av.TotalInterest > sb.TotalInterest {
		t.Errorf("avalanche interest %s > snowball %s", av.TotalInterest, sb.TotalInterest)
	}
	if av.TotalInterest >= min.TotalInterest || av.Months >= min.Months {
		t.Errorf("avalanche (%s, %d mo) should beat minimums (%s, %d mo)", av.TotalInterest, av.Months, min.TotalInterest, min.Months)
	}
	if av.Debts[0].Name != "Visa" {
		t.Errorf("avalanche first payoff = %s, want Visa", av.Debts[0].Name)
	}
	if sb.Debts[0].Name != "Store Card" {
		t.Errorf("snowball first payoff = %s, want Store Card", sb.Debts[0].Name)
	}
}

func TestZeroInterestSingleDebt(t *testing.T) {
	p, err := NewCalculator().Plan(PlanRequest{
		Debts:         []Debt{{Name: "Loan", Balance: FromDollars(1000), MinimumPayment: FromDollars(100), DueDay: 1}},
		MonthlyBudget: FromDollars(250),
		Strategy:      Avalanche,
		StartDate:     start,
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.Months != 4 || p.TotalInterest != 0 {
		t.Fatalf("months=%d interest=%s, want 4 and $0.00", p.Months, p.TotalInterest)
	}
	// Start is Nov 21, due day 1 -> first payment Dec 1, last payment Mar 1.
	want := time.Date(2027, time.March, 1, 0, 0, 0, 0, time.Local)
	if !p.DebtFreeDate.Equal(want) {
		t.Fatalf("debt free %s, want %s", p.DebtFreeDate, want)
	}
}

func TestErrors(t *testing.T) {
	calc := NewCalculator()
	if _, err := calc.Plan(PlanRequest{Strategy: Avalanche}); !errors.Is(err, ErrNoDebts) {
		t.Errorf("want ErrNoDebts, got %v", err)
	}
	if _, err := calc.Plan(PlanRequest{Debts: sampleDebts(), MonthlyBudget: FromDollars(100), Strategy: Avalanche}); !errors.Is(err, ErrBudgetTooLow) {
		t.Errorf("want ErrBudgetTooLow, got %v", err)
	}
	neverEnds := []Debt{{Name: "Bad", Balance: FromDollars(10000), APR: 30, MinimumPayment: FromDollars(50), DueDay: 1}}
	if _, err := calc.Plan(PlanRequest{Debts: neverEnds, Strategy: MinimumOnly}); !errors.Is(err, ErrNeverPaidOff) {
		t.Errorf("want ErrNeverPaidOff, got %v", err)
	}
}

func TestDueDate(t *testing.T) {
	jan31 := time.Date(2027, time.January, 31, 0, 0, 0, 0, time.Local)
	if got := dueDate(jan31, 1, 31); got.Day() != 28 || got.Month() != time.February {
		// start is on the due day, so period 0 is Jan 31 and period 1 is Feb 28.
		t.Errorf("got %s, want Feb 28", got.Format("2006-01-02"))
	}
	if got := dueDate(start, 0, 15); got.Month() != time.December || got.Day() != 15 {
		t.Errorf("got %s, want Dec 15", got.Format("2006-01-02"))
	}
}

func TestMoneyString(t *testing.T) {
	cases := map[Money]string{0: "$0.00", 5: "$0.05", 123456789: "$1,234,567.89", -1050: "-$10.50"}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("%d: got %s want %s", in, got, want)
		}
	}
}

func TestAdjustChangesOnePeriod(t *testing.T) {
	base := PlanRequest{Debts: sampleDebts(), MonthlyBudget: FromDollars(800), Strategy: Avalanche, StartDate: start}
	calc := NewCalculator()
	plain, err := calc.Plan(base)
	if err != nil {
		t.Fatal(err)
	}

	extra := base
	extra.Adjust = func(period int, budget Money) Money {
		if period == 0 {
			return budget + FromDollars(2000)
		}
		return budget
	}
	withLump, err := calc.Plan(extra)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := withLump.Schedule[0].TotalPaid, FromDollars(2800); got != want {
		t.Errorf("first period paid %s, want %s", got, want)
	}
	if withLump.TotalInterest >= plain.TotalInterest || withLump.Months > plain.Months {
		t.Errorf("extra payment should save interest: %s vs %s", withLump.TotalInterest, plain.TotalInterest)
	}

	short := base
	short.Adjust = func(period int, budget Money) Money {
		if period == 0 {
			return FromDollars(100) // less than the $405 of minimums
		}
		return budget
	}
	p, err := calc.Plan(short)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Schedule[0].TotalPaid; got != FromDollars(100) {
		t.Errorf("short month paid %s, want $100.00", got)
	}
	for _, pay := range p.Schedule[0].Payments {
		if pay.DebtID != 0 && pay.Amount < 0 {
			t.Errorf("negative payment %+v", pay)
		}
	}
}

func TestCustomOrder(t *testing.T) {
	// Car: 8000 @ 6.5%, Visa: 4500 @ 24.99%, Store: 900 @ 18%.
	firstPaidOff := func(o Order) string {
		p, err := NewCalculator().Plan(PlanRequest{Debts: sampleDebts(), MonthlyBudget: FromDollars(800), Strategy: Custom, Order: o, StartDate: start})
		if err != nil {
			t.Fatal(err)
		}
		return p.Debts[0].Name
	}
	cases := []struct {
		order Order
		want  string
	}{
		{Order{By: OrderByInterest, First: OrderHighFirst}, "Visa"},
		{Order{By: OrderByBalance, First: OrderLowFirst}, "Store Card"},
		{Order{By: OrderByBalance, First: OrderHighFirst}, "Car"}, // the extra goes to the $8,000 car loan
		{Order{By: OrderByInterest, First: OrderLowFirst}, "Car"}, // 6.5% is the lowest rate
	}
	for _, c := range cases {
		if got := firstPaidOff(c.order); got != c.want {
			t.Errorf("%s: first paid off %s, want %s", c.order.Describe(), got, c.want)
		}
	}

	// Highest balance first sends the extra to the car loan in month one.
	p, _ := NewCalculator().Plan(PlanRequest{Debts: sampleDebts(), MonthlyBudget: FromDollars(800), Strategy: Custom,
		Order: Order{By: OrderByBalance, First: OrderHighFirst}, StartDate: start})
	for _, pay := range p.Schedule[0].Payments {
		if pay.Debt == "Car" && pay.Amount <= FromDollars(250) {
			t.Errorf("car should get the extra, paid %s", pay.Amount)
		}
	}
}

func TestPrimaryDebtGetsTheExtraFirst(t *testing.T) {
	// Car: 8000 @ 6.5%, Visa: 4500 @ 24.99%, Store: 900 @ 18%.
	debts := sampleDebts()
	for i := range debts {
		debts[i].ID = int64(i + 1)
	}
	plan := func(first int64) *Plan {
		p, err := NewCalculator().Plan(PlanRequest{Debts: debts, MonthlyBudget: FromDollars(800), Strategy: Avalanche, First: first, StartDate: start})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if got := plan(0).Debts[0].Name; got != "Visa" {
		t.Fatalf("avalanche pays off %s first, want Visa", got)
	}

	// The car loan as primary: it gets the $395 extra in month one, and is
	// paid off first even though it has the lowest rate.
	car := plan(1)
	for _, pay := range car.Schedule[0].Payments {
		if pay.Debt == "Car" && pay.Amount != FromDollars(250+395) {
			t.Errorf("car paid %s in month one, want $645.00", pay.Amount)
		}
	}
	if got := car.Debts[0].Name; got != "Car" {
		t.Errorf("first paid off %s, want Car", got)
	}
	// Then the strategy's order takes over: Visa (24.99%) before Store (18%).
	if got := car.Debts[1].Name; got != "Visa" {
		t.Errorf("second paid off %s, want Visa", got)
	}
	if car.TotalInterest <= plan(0).TotalInterest {
		t.Errorf("paying the low-rate car first should cost more interest: %s vs %s", car.TotalInterest, plan(0).TotalInterest)
	}

	// A primary that isn't in the plan (inactive, paid off) changes nothing.
	if got, want := plan(99).TotalInterest, plan(0).TotalInterest; got != want {
		t.Errorf("unknown primary changed the plan: %s vs %s", got, want)
	}
}

func TestPayoffTarget(t *testing.T) {
	// Car: 8000 @ 6.5% is paid off last under avalanche.
	plan := func(target *time.Time) *Plan {
		t.Helper()
		debts := sampleDebts()
		for i := range debts {
			debts[i].ID = int64(i + 1)
		}
		debts[0].PayoffBy = target
		p, err := NewCalculator().Plan(PlanRequest{Debts: debts, MonthlyBudget: FromDollars(800), Strategy: Avalanche, StartDate: start})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	carPayoff := func(p *Plan) time.Time {
		for _, d := range p.Debts {
			if d.Name == "Car" {
				return d.PayoffDate
			}
		}
		t.Fatal("no car")
		return time.Time{}
	}
	monthOf := func(d time.Time) time.Time { return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.Local) }

	base := plan(nil)
	natural := monthOf(carPayoff(base))

	// Six months sooner: met from the same $800, no warning.
	goal := natural.AddDate(0, -6, 0)
	met := plan(&goal)
	if got := carPayoff(met); !got.Before(goal.AddDate(0, 1, 0)) {
		t.Errorf("car paid off %s, want by %s", got.Format("Jan 2006"), goal.Format("Jan 2006"))
	}
	if len(met.PromoMisses) != 0 {
		t.Errorf("met target should not warn: %+v", met.PromoMisses)
	}
	for _, m := range met.Schedule {
		if m.TotalPaid > FromDollars(800) {
			t.Fatalf("month %d paid %s, over the $800 budget", m.Number, m.TotalPaid)
		}
	}
	// The car got more than its minimum in month one (before Visa's extra).
	for _, pay := range met.Schedule[0].Payments {
		if pay.Debt == "Car" && pay.Amount <= FromDollars(250) {
			t.Errorf("car paid %s in month one, want more than its $250 minimum", pay.Amount)
		}
	}

	// Three months from now can't be met with $800: a Target miss, paying
	// what it can.
	soon := monthOf(start).AddDate(0, 3, 0)
	short := plan(&soon)
	if len(short.PromoMisses) != 1 {
		t.Fatalf("want one miss, got %+v", short.PromoMisses)
	}
	m := short.PromoMisses[0]
	if !m.Target || m.Debt != "Car" || !m.Ends.Equal(soon) || m.Left <= 0 || m.Owed != FromDollars(8000) || m.Payments < 1 {
		t.Errorf("miss = %+v", m)
	}

	// A target after the plan already pays it off changes nothing.
	late := natural.AddDate(0, 6, 0)
	if got, want := plan(&late).TotalInterest, base.TotalInterest; got != want {
		t.Errorf("late target changed the plan: %s vs %s", got, want)
	}
}

func TestTargetDue(t *testing.T) {
	// $1,200 at 0% over 12 payments: $100 each.
	if got := targetDue(FromDollars(1200), 0, 12); got != FromDollars(100) {
		t.Errorf("0%%: %s", got)
	}
	// The last payment is the whole balance.
	if got := targetDue(12345, 24.99, 1); got != 12345 {
		t.Errorf("last: %s", got)
	}
	// Paying the due every month (interest on what's left) clears it.
	bal, apr, n := FromDollars(4761.08), 24.99, 12
	for i := n; i >= 1; i-- {
		bal -= targetDue(bal, apr, i)
		if bal < 0 {
			t.Fatalf("overpaid with %d to go", i)
		}
		bal += MonthlyInterest(bal, apr)
	}
	if bal > 0 {
		t.Errorf("%s left after %d payments", bal, n)
	}
}

func TestMinimumOnlyUsesOnlyAddedMoney(t *testing.T) {
	req := PlanRequest{Debts: sampleDebts(), Strategy: MinimumOnly, StartDate: start}
	plain, err := NewCalculator().Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := plain.Schedule[0].TotalPaid, MinimumTotal(sampleDebts()); got != want {
		t.Fatalf("minimum-only first month paid %s, want %s", got, want)
	}
	req.Adjust = func(period int, budget Money) Money {
		if period == 0 {
			return budget + FromDollars(1000)
		}
		return budget
	}
	extra, err := NewCalculator().Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := extra.Schedule[0].TotalPaid, MinimumTotal(sampleDebts())+FromDollars(1000); got != want {
		t.Errorf("with $1,000 added, first month paid %s, want %s", got, want)
	}
	if extra.TotalInterest >= plain.TotalInterest {
		t.Errorf("added money should cut interest: %s vs %s", extra.TotalInterest, plain.TotalInterest)
	}
}

func TestAllocatePaysSetAmounts(t *testing.T) {
	debts := sampleDebts()
	for i := range debts {
		debts[i].ID = int64(i + 1) // Car 1, Visa 2, Store 3
	}
	req := PlanRequest{Debts: debts, MonthlyBudget: FromDollars(800), Strategy: Avalanche, StartDate: start,
		Allocate: func(period int) map[int64]Money {
			if period != 0 {
				return nil
			}
			// Car: min, Visa: min, Store: $300 (min $35 + $265 extra).
			return map[int64]Money{1: FromDollars(250), 2: FromDollars(120), 3: FromDollars(300)}
		},
		Adjust: func(period int, budget Money) Money {
			if period == 0 {
				return FromDollars(670)
			}
			return budget
		},
	}
	p, err := NewCalculator().Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Money{}
	for _, pay := range p.Schedule[0].Payments {
		got[pay.Debt] = pay.Amount
	}
	if got["Car"] != FromDollars(250) || got["Visa"] != FromDollars(120) || got["Store Card"] != FromDollars(300) {
		t.Errorf("first month payments = %v", got)
	}
	// Later months go back to the strategy (extra to Visa, highest rate).
	for _, pay := range p.Schedule[1].Payments {
		if pay.Debt == "Visa" && pay.Amount <= FromDollars(120) {
			t.Errorf("month 2 Visa paid %s, want minimum + extra", pay.Amount)
		}
	}
}

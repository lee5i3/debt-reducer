package debt

import (
	"testing"
	"time"
)

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.Local) }

// promoAccount is a 0% promotional account (as the debt service saves it)
// with a low minimum that wouldn't clear its purchases on its own.
func promoAccount(items ...PromoItem) Debt {
	d := Debt{ID: 2, Name: "Store", Type: TypePromo, MinimumPayment: FromDollars(25), DueDay: 10, Promos: items}
	d.Balance = d.PromoTotal()
	return d
}

func card() Debt {
	return Debt{ID: 1, Name: "Visa", Type: TypeCard, Balance: FromDollars(5000), APR: 24.99, MinimumPayment: FromDollars(150), DueDay: 15}
}

// promoLeftBy replays the plan's payments to the promo account and returns
// what was still owed on each purchase after its last payment before it
// expired, keyed by end date.
func promoLeftBy(t *testing.T, p *Plan, d Debt) map[time.Time]Money {
	t.Helper()
	acct := d
	acct.Promos = sortPromos(d.Promos)
	left := map[time.Time]Money{}
	for _, m := range p.Schedule {
		for _, pay := range m.Payments {
			if pay.DebtID != d.ID {
				continue
			}
			acct.PayPromos(pay.Principal)
			for _, it := range acct.Promos {
				if pay.Date.Before(it.Ends) {
					left[it.Ends] = it.Remaining
				}
			}
		}
	}
	return left
}

// Avalanche would send every extra dollar to the card and leave the 0%
// account on its $25 minimum; the plan must still clear each purchase
// before it expires.
func TestPlanClearsPromosBeforeTheyExpire(t *testing.T) {
	promo := promoAccount(
		PromoItem{Remaining: FromDollars(600), Ends: day(2027, time.April, 1)},
		PromoItem{Remaining: FromDollars(1800), Ends: day(2027, time.October, 1)},
	)
	for _, s := range []Strategy{Avalanche, Snowball, Custom} {
		p, err := NewCalculator().Plan(PlanRequest{
			Debts: []Debt{card(), promo}, MonthlyBudget: FromDollars(900), Strategy: s, StartDate: start,
		})
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		if len(p.PromoMisses) != 0 {
			t.Errorf("%s: misses %+v, want none", s, p.PromoMisses)
		}
		for ends, left := range promoLeftBy(t, p, promo) {
			if left != 0 {
				t.Errorf("%s: purchase ending %s still owes %s at its last payment", s, ends.Format("2006-01-02"), left)
			}
		}
		for _, m := range p.Schedule {
			if m.TotalPaid > p.MonthlyBudget {
				t.Errorf("%s: month %d paid %s, over budget %s", s, m.Number, m.TotalPaid, p.MonthlyBudget)
			}
		}
	}
}

// The deadline money is the least that clears the purchases, not the whole
// budget: the rest still goes to the card by strategy.
func TestPromoTopUpLeavesTheRestToTheStrategy(t *testing.T) {
	promo := promoAccount(PromoItem{Remaining: FromDollars(1200), Ends: day(2027, time.May, 20)})
	p, err := NewCalculator().Plan(PlanRequest{
		Debts: []Debt{card(), promo}, MonthlyBudget: FromDollars(900), Strategy: Avalanche, StartDate: start,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Payments on Dec 10 .. May 10 fall before May 20: six of $200.
	first := p.Schedule[0]
	for _, pay := range first.Payments {
		switch pay.DebtID {
		case promo.ID:
			if pay.Amount != FromDollars(200) {
				t.Errorf("promo first payment %s, want $200.00", pay.Amount)
			}
		case 1:
			if pay.Amount != FromDollars(700) {
				t.Errorf("card first payment %s, want $700.00 (budget less the promo's share)", pay.Amount)
			}
		}
	}
}

// A budget that can't cover the deadline reports the purchase and what
// will be left on it.
func TestPlanReportsPromoItCantClear(t *testing.T) {
	promo := promoAccount(PromoItem{Remaining: FromDollars(3000), Ends: day(2027, time.February, 1)})
	p, err := NewCalculator().Plan(PlanRequest{
		Debts: []Debt{card(), promo}, MonthlyBudget: FromDollars(1000), Strategy: Avalanche, StartDate: start,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Dec 10 and Jan 10 come before Feb 1: $850 each after the card's $150.
	want := PromoMiss{DebtID: promo.ID, Debt: "Store", Ends: day(2027, time.February, 1), Left: FromDollars(1300),
		Owed: FromDollars(3000), Payments: 2}
	if len(p.PromoMisses) != 1 || p.PromoMisses[0] != want {
		t.Fatalf("misses = %+v, want [%+v]", p.PromoMisses, want)
	}
	if got := p.PromoMisses[0].PaidInTime(); got != FromDollars(1700) {
		t.Errorf("paid in time %s, want $1,700.00", got)
	}
}

func TestPromoMissPerMonth(t *testing.T) {
	tests := []struct {
		left     Money
		payments int
		want     Money
	}{
		{32590, 3, FromDollars(109)}, // $108.64 rounds up to the dollar
		{FromDollars(1300), 2, FromDollars(650)},
		{100, 1, FromDollars(1)},
		{FromDollars(50), 0, FromDollars(50)}, // no payments: all of it
	}
	for _, tt := range tests {
		if got := (PromoMiss{Left: tt.left, Payments: tt.payments}).PerMonth(); got != tt.want {
			t.Errorf("PerMonth(%s over %d) = %s, want %s", tt.left, tt.payments, got, tt.want)
		}
	}
}

// A month with amounts set by hand pays what was set; later months catch up.
func TestPromoTopUpRespectsSetAmounts(t *testing.T) {
	promo := promoAccount(PromoItem{Remaining: FromDollars(1200), Ends: day(2027, time.May, 20)})
	p, err := NewCalculator().Plan(PlanRequest{
		Debts: []Debt{card(), promo}, MonthlyBudget: FromDollars(900), Strategy: Avalanche, StartDate: start,
		Allocate: func(period int) map[int64]Money {
			if period == 0 {
				return map[int64]Money{promo.ID: FromDollars(50)}
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, pay := range p.Schedule[0].Payments {
		if pay.DebtID == promo.ID && pay.Amount != FromDollars(50) {
			t.Errorf("promo payment in a set month %s, want $50.00", pay.Amount)
		}
	}
	if len(p.PromoMisses) != 0 {
		t.Errorf("misses %+v, want none (later months catch up)", p.PromoMisses)
	}
	// $1,150 left over five payments.
	for _, pay := range p.Schedule[1].Payments {
		if pay.DebtID == promo.ID && pay.Amount != FromDollars(230) {
			t.Errorf("promo second payment %s, want $230.00", pay.Amount)
		}
	}
}

// Minimums only stays a baseline: freed minimums don't become deadline money.
func TestMinimumOnlyDoesNotTopUpPromos(t *testing.T) {
	promo := promoAccount(PromoItem{Remaining: FromDollars(1200), Ends: day(2027, time.May, 20)})
	p, err := NewCalculator().Plan(PlanRequest{Debts: []Debt{card(), promo}, Strategy: MinimumOnly, StartDate: start})
	if err != nil {
		t.Fatal(err)
	}
	for _, pay := range p.Schedule[0].Payments {
		if pay.DebtID == promo.ID && pay.Amount != FromDollars(25) {
			t.Errorf("promo payment %s, want the $25.00 minimum", pay.Amount)
		}
	}
	if len(p.PromoMisses) != 1 {
		t.Errorf("misses %+v, want the purchase reported", p.PromoMisses)
	}
}

func TestPromoDue(t *testing.T) {
	s := day(2026, time.November, 21) // due on the 10th: Dec 10 is the first payment
	tests := []struct {
		name   string
		promos []PromoItem
		period int
		want   Money
	}{
		{"one purchase, six payments", []PromoItem{{Remaining: FromDollars(1200), Ends: day(2027, time.May, 20)}}, 0, FromDollars(200)},
		{"rounds up", []PromoItem{{Remaining: 1000, Ends: day(2027, time.February, 20)}}, 0, 334},
		{"later period, fewer payments", []PromoItem{{Remaining: FromDollars(1200), Ends: day(2027, time.May, 20)}}, 3, FromDollars(400)},
		{"earlier purchase sets the pace", []PromoItem{
			{Remaining: FromDollars(600), Ends: day(2027, time.January, 20)}, // 2 payments: $300
			{Remaining: FromDollars(600), Ends: day(2027, time.December, 20)},
		}, 0, FromDollars(300)},
		{"later purchase sets the pace", []PromoItem{
			{Remaining: FromDollars(100), Ends: day(2027, time.January, 20)},
			{Remaining: FromDollars(1100), Ends: day(2027, time.March, 20)}, // $1,200 over 4: $300
		}, 0, FromDollars(300)},
		{"expired purchase sets no deadline", []PromoItem{{Remaining: FromDollars(500), Ends: day(2026, time.December, 1)}}, 0, 0},
		{"paid off", []PromoItem{{Remaining: 0, Ends: day(2027, time.May, 20)}}, 0, 0},
	}
	for _, tt := range tests {
		if got := promoDue(tt.promos, s, tt.period, 10); got != tt.want {
			t.Errorf("%s: promoDue = %s, want %s", tt.name, got, tt.want)
		}
	}
}

func TestPayPromos(t *testing.T) {
	d := Debt{Promos: []PromoItem{{Remaining: 100}, {Remaining: 300}}}
	d.PayPromos(250)
	if d.Promos[0].Remaining != 0 || d.Promos[1].Remaining != 150 {
		t.Errorf("after paying 250: %+v", d.Promos)
	}
	d.PayPromos(-20) // interest goes on the last purchase
	if d.Promos[1].Remaining != 170 {
		t.Errorf("after interest: %+v", d.Promos)
	}
}

// A month whose payment is already set (here the promo skipped in the
// month under way) doesn't count toward the payments left, so the
// suggested extra is enough to clear the purchase.
func TestPromoMissCountsOnlyOpenPayments(t *testing.T) {
	nov := day(2026, time.November, 1)
	debts := []Debt{
		{ID: 1, Name: "Card", Type: TypeCard, Balance: FromDollars(15000), APR: 12, MinimumPayment: FromDollars(560), DueDay: 2},
		promoAccount(PromoItem{Remaining: 112590, Ends: day(2027, time.February, 28)}),
	}
	debts[1].MinimumPayment, debts[1].DueDay = FromDollars(100), 8
	plan := func(budget Money) *Plan {
		t.Helper()
		p, err := NewCalculator().Plan(PlanRequest{
			Debts: debts, MonthlyBudget: budget, Strategy: Avalanche, StartDate: nov,
			Adjust: func(period int, b Money) Money {
				if period == 0 {
					return FromDollars(560)
				}
				return b
			},
			Allocate: func(period int) map[int64]Money {
				if period == 0 {
					return map[int64]Money{1: FromDollars(560), 2: 0} // card paid, promo skipped
				}
				return nil
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	p := plan(FromDollars(912))
	want := PromoMiss{DebtID: 2, Debt: "Store", Ends: day(2027, time.February, 28), Left: 6990, Owed: 112590, Payments: 3}
	if len(p.PromoMisses) != 1 || p.PromoMisses[0] != want {
		t.Fatalf("misses = %+v, want [%+v]", p.PromoMisses, want)
	}
	add := p.PromoMisses[0].PerMonth()
	if add != FromDollars(24) {
		t.Errorf("per month %s, want $24.00 ($69.90 over 3 payments)", add)
	}
	if p := plan(FromDollars(912) + add); len(p.PromoMisses) != 0 {
		t.Errorf("with the suggested extra: misses %+v, want none", p.PromoMisses)
	}
}

// With RoundUp, the money that clears a promotion is whole dollars.
func TestPromoTopUpRoundsUp(t *testing.T) {
	promo := promoAccount(PromoItem{Remaining: 100000, Ends: day(2027, time.February, 20)}) // $1,000 over 3 payments
	p, err := NewCalculator().Plan(PlanRequest{
		Debts: []Debt{card(), promo}, MonthlyBudget: FromDollars(900), Strategy: Avalanche, StartDate: start, RoundUp: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, pay := range p.Schedule[0].Payments {
		if pay.DebtID == promo.ID && pay.Amount != FromDollars(334) {
			t.Errorf("promo payment %s, want $334.00 ($333.34 rounded up)", pay.Amount)
		}
	}
	if UpToDollar(6239) != 6300 || UpToDollar(6300) != 6300 || UpToDollar(0) != 0 {
		t.Error("UpToDollar")
	}
}

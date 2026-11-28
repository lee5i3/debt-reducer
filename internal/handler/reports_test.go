package handler_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestDebtReportPage(t *testing.T) {
	e := newEnv(t)
	visa := e.addDebt("Visa", 4500, 120, 24.99)
	e.addDebt("Store", 300, 35, 18)
	e.setupPlan(100)

	u := wantRedirect(t, e.get("/reports"))
	if u.Path != "/reports/debts" {
		t.Fatalf("Location = %s", u)
	}

	rec := e.get("/reports/debts")
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec,
		"<h1>Debt summary</h1>",
		`title="The order your plan pays them off">#</span>`,
		`aria-label="Paid off 1st">1</span>`, `aria-label="Paid off 2nd">2</span>`,
		`href="/reports/debts" class="report-link" aria-current="page"`,
		"Owed now", "Interest to come", "Total left to pay", "Debt free",
		"<strong>Visa</strong>", "<strong>Store</strong>",
		"Total · 2 debts",
		"Started at", "Paid so far", "Next payment", "Gets extra money",
		`href="`+debtPath(visa.ID, "")+`"`,
	)
	// The sidebar has Reports between Simulate and Debts.
	body := rec.Body.String()
	sim, rep, debts := strings.Index(body, `href="/simulate"`), strings.Index(body, `href="/reports"`), strings.Index(body, `href="/debts"`)
	if sim < 0 || rep < sim || debts < rep {
		t.Errorf("sidebar order: simulate %d, reports %d, debts %d", sim, rep, debts)
	}

	// No active debts: Reports goes to the debt list, like Plan and Simulate.
	wantRedirect(t, e.postForm(debtPath(visa.ID, "/delete"), nil))
	e2 := newEnv(t)
	u = wantRedirect(t, e2.get("/reports/debts"))
	if u.Path != "/debts" {
		t.Fatalf("empty: Location = %s", u)
	}
}

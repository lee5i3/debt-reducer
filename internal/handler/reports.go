package handler

import (
	"net/http"

	"github.com/lee5i3/debt-reducer/internal/service"
	"github.com/lee5i3/debt-reducer/web/views/pages"
)

// ReportsPage opens the first report. Reports each have their own URL
// under /reports, listed on the left of the page.
func (h *Handler) ReportsPage(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/reports/debts", http.StatusSeeOther)
}

// DebtReportPage is the Debt summary: every debt in the plan, when it's
// paid off, what it costs in interest, and its details.
func (h *Handler) DebtReportPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tp, err := h.plans.Tracked(ctx)
	if err != nil {
		h.errorPage(w, r, "reports", err)
		return
	}
	stored, err := h.debts.List(ctx)
	if err != nil {
		h.errorPage(w, r, "reports", err)
		return
	}
	h.render(w, r, http.StatusOK, pages.DebtReportPage(pages.ReportData{
		Shell:    h.shellFrom(r, "reports", tp),
		Plan:     tp,
		Report:   service.SummarizeDebts(tp, stored),
		AsOf:     today(),
		Strategy: tp.Strategy,
		Order:    tp.Order,
	}))
}

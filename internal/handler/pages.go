package handler

import (
	"net/http"
	"strings"
	"time"
)

func notice(r *http.Request) string {
	q := r.URL.Query()
	name := strings.TrimSpace(q.Get("name"))
	if name == "" {
		name = "Debt"
	}
	switch q.Get("msg") {
	case "added":
		return name + " added. Your plan has been updated."
	case "updated":
		return name + " updated. Your plan has been updated."
	case "deleted":
		return name + " deleted."
	case "activated":
		return name + " is back in your plan and Simulate. Months already marked since its start date count its minimum payment."
	case "deactivated":
		return name + " is now left out of your plan and Simulate."
	case "primary":
		return name + " is now your primary debt: it gets your extra money first. Your plan has been updated."
	case "not-primary":
		return name + " is no longer your primary debt. Your plan has been updated."
	case "target":
		if m, err := time.ParseInLocation("2006-01", q.Get("m"), time.Local); err == nil {
			return name + " will be paid off by " + m.Format("January 2006") + ". Your plan has been updated."
		}
		return name + " has a payoff target. Your plan has been updated."
	case "no-target":
		return name + "'s payoff target is removed. Your plan has been updated."
	case "settings":
		return "Settings saved."
	}
	return ""
}

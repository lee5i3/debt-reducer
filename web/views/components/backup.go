package components

import (
	"strconv"

	"github.com/lee5i3/debt-reducer/internal/service"
)

// debtCountText is "4" or "4 (1 inactive)".
func debtCountText(b service.BackupInfo) string {
	s := strconv.Itoa(b.Debts)
	if b.Inactive > 0 {
		s += " (" + strconv.Itoa(b.Inactive) + " inactive)"
	}
	return s
}

// markedText is "None" or "13, to Oct 2026".
func markedText(b service.BackupInfo) string {
	if b.MarkedMonths == 0 {
		return "None"
	}
	s := strconv.Itoa(b.MarkedMonths)
	if !b.LastMarked.IsZero() {
		s += ", to " + b.LastMarked.Format("Jan 2006")
	}
	return s
}

// versionText is how the app version that made a backup reads.
func versionText(v string) string {
	switch v {
	case "":
		return "Unknown"
	case "dev":
		return "Development build"
	}
	return v
}

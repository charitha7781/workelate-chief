// Package price selects the valid supplier quote and computes its yearly cost,
// the increase over today's cost in rupees and basis points, and the year-one total.
package price

import (
	"fmt"
	"time"

	"chief/internal/agreement"
	"chief/internal/asof"
)

// Quote is one supplier quotation with the fields the rules check.
type Quote struct {
	ID           string
	Parent       string
	Lot          string
	Revision     int
	Status       string
	At           time.Time
	Effective    time.Time
	AccessEnds   *time.Time // nil when the quote never expires
	FromSupplier bool       // attached to a received email from the agreement's supplier sender
	Text         string
}

// Eligible reports whether a quote can be used at the clock time.
func Eligible(q Quote, parent, lot string, clock time.Time) bool {
	if q.Parent != parent || q.Lot != lot || q.Status != "issued" || !q.FromSupplier {
		return false
	}
	if !asof.Visible(q.At, clock) || !asof.Visible(q.Effective, clock) {
		return false
	}
	if q.AccessEnds != nil && !clock.Before(*q.AccessEnds) {
		return false
	}
	return true
}

// Latest returns the eligible quote with the highest revision, if there is one.
// A tie on revision goes to the most recent quote.
func Latest(quotes []Quote, parent, lot string, clock time.Time) (Quote, bool) {
	var best Quote
	found := false
	for _, q := range quotes {
		if !Eligible(q, parent, lot, clock) {
			continue
		}
		if !found || q.Revision > best.Revision || (q.Revision == best.Revision && q.At.After(best.At)) {
			best, found = q, true
		}
	}
	return best, found
}

// annual turns one price line into a yearly amount. Monthly lines are multiplied by 12;
// yearly lines are used as printed.
func annual(l agreement.Line) int64 {
	switch l.Term {
	case "month":
		return l.Amount * 12
	case "year":
		return l.Amount
	default:
		return 0
	}
}

// RecurringAnnual is the yearly cost of the mandatory recurring lines, Fleet and Dispatch.
// Optional GPS, one-time lines and refundable deposits are left out.
func RecurringAnnual(text string) (int64, error) {
	var total int64
	seen := map[string]bool{}
	for _, l := range agreement.Lines(text) {
		if l.Name == "Fleet" || l.Name == "Dispatch" {
			seen[l.Name] = true
			total += annual(l)
		}
	}
	if !seen["Fleet"] || !seen["Dispatch"] {
		return 0, fmt.Errorf("quote is missing a Fleet or Dispatch line")
	}
	return total, nil
}

// OneTime returns the Mobilisation charge, which counts once, in year one.
func OneTime(text string) int64 {
	for _, l := range agreement.Lines(text) {
		if l.Name == "Mobilisation" && l.Term == "once" {
			return l.Amount
		}
	}
	return 0
}

// Comparison is the quote measured against what the company pays today.
type Comparison struct {
	QuoteAnnual int64 // recurring yearly cost of the quote
	Current     int64 // recurring yearly cost today
	Increase    int64 // QuoteAnnual - Current
	BPS         int64 // increase in basis points, rounded half away from zero
	YearOne     int64 // QuoteAnnual plus the one-time Mobilisation charge
}

// Compare measures a quote against today's yearly cost.
func Compare(q Quote, currentAnnual int64) (Comparison, error) {
	if currentAnnual <= 0 {
		return Comparison{}, fmt.Errorf("current annual cost must be positive, got %d", currentAnnual)
	}
	recurring, err := RecurringAnnual(q.Text)
	if err != nil {
		return Comparison{}, err
	}
	increase := recurring - currentAnnual
	return Comparison{
		QuoteAnnual: recurring,
		Current:     currentAnnual,
		Increase:    increase,
		BPS:         roundDiv(10000*increase, currentAnnual),
		YearOne:     recurring + OneTime(q.Text),
	}, nil
}

// roundDiv divides and rounds to the nearest integer, with halves going away from zero.
func roundDiv(num, den int64) int64 {
	if den < 0 {
		num, den = -num, -den
	}
	if num >= 0 {
		return (2*num + den) / (2 * den)
	}
	return -((2*(-num) + den) / (2 * den))
}

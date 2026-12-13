// Package agreement finds the signed contract, the riders in force, the lot, the booking desk and the cut-off.
package agreement

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"chief/internal/asof"
)

// Line is one price line, such as "Fleet | INR 4,00,000 | month".
type Line struct {
	Name   string
	Amount int64  // whole INR
	Term   string // "month", "once" or "year"
}

// ParseINR reads an Indian-format amount such as "4,00,000" as whole rupees.
func ParseINR(s string) (int64, error) {
	clean := strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	return strconv.ParseInt(clean, 10, 64)
}

// ParseLine reads one "Name | INR amount | term" line. Any other text reports false.
func ParseLine(s string) (Line, bool) {
	parts := strings.Split(s, "|")
	if len(parts) != 3 {
		return Line{}, false
	}
	amount := strings.TrimSpace(parts[1])
	if !strings.HasPrefix(amount, "INR ") {
		return Line{}, false
	}
	value, err := ParseINR(strings.TrimPrefix(amount, "INR "))
	if err != nil {
		return Line{}, false
	}
	return Line{Name: strings.TrimSpace(parts[0]), Amount: value, Term: strings.TrimSpace(parts[2])}, true
}

// Lines returns every price line in a document's text, in order.
func Lines(text string) []Line {
	var out []Line
	for _, s := range strings.Split(text, "\n") {
		if l, ok := ParseLine(s); ok {
			out = append(out, l)
		}
	}
	return out
}

// monthly returns the monthly amount of the named line, or 0 when there is none.
func monthly(text, name string) int64 {
	for _, l := range Lines(text) {
		if l.Name == name && l.Term == "month" {
			return l.Amount
		}
	}
	return 0
}

var (
	lotPattern  = regexp.MustCompile(`Schedule (\S+?)\.`)
	bookPattern = regexp.MustCompile(`Write to (\S+) before (\S+) to keep`)
)

// Contract is the signed parent agreement.
type Contract struct {
	ID     string
	Lot    string
	Desk   string
	Cutoff time.Time
	Fleet  int64 // monthly fleet charge
}

// ParseContract reads the schedule, booking desk, cut-off and fleet charge from the signed text.
func ParseContract(id, text string) (Contract, error) {
	lot := lotPattern.FindStringSubmatch(text)
	book := bookPattern.FindStringSubmatch(text)
	if lot == nil || book == nil {
		return Contract{}, fmt.Errorf("contract %s: schedule or booking clause missing", id)
	}
	cutoff, err := asof.Parse(book[2])
	if err != nil {
		return Contract{}, fmt.Errorf("contract %s: cut-off: %w", id, err)
	}
	fleet := monthly(text, "Fleet")
	if fleet == 0 {
		return Contract{}, fmt.Errorf("contract %s: no monthly fleet charge", id)
	}
	return Contract{ID: id, Lot: lot[1], Desk: book[1], Cutoff: cutoff, Fleet: fleet}, nil
}

// Rider is an amendment to a contract, in one series such as B or F.
type Rider struct {
	ID        string
	Parent    string
	Series    string
	Signed    bool
	At        time.Time // when it was recorded
	Effective time.Time // when it takes effect
	Standby   int64     // monthly standby charge
}

// ParseRider builds a rider from its stored fields and text.
func ParseRider(id, parent, series, status, at, effective, text string) (Rider, error) {
	recorded, err := asof.Parse(at)
	if err != nil {
		return Rider{}, fmt.Errorf("rider %s: at: %w", id, err)
	}
	live, err := asof.Parse(effective)
	if err != nil {
		return Rider{}, fmt.Errorf("rider %s: effective: %w", id, err)
	}
	return Rider{
		ID:        id,
		Parent:    parent,
		Series:    series,
		Signed:    status == "signed",
		At:        recorded,
		Effective: live,
		Standby:   monthly(text, "Standby vehicles"),
	}, nil
}

// LatestPerSeries keeps, for each series, the latest signed rider that was recorded
// and takes effect at or before the clock time. Drafts never count.
func LatestPerSeries(riders []Rider, clock time.Time) map[string]Rider {
	latest := map[string]Rider{}
	for _, r := range riders {
		if !r.Signed || !asof.Visible(r.At, clock) || !asof.Visible(r.Effective, clock) {
			continue
		}
		if cur, ok := latest[r.Series]; !ok || r.At.After(cur.At) {
			latest[r.Series] = r
		}
	}
	return latest
}

// Result is the agreement as it stood at the clock time.
type Result struct {
	Source   string
	Riders   []string
	Lot      string
	Desk     string
	Cutoff   time.Time
	Original int64 // annual, fleet only
	Current  int64 // annual, fleet plus the standby charge of riders in force
}

// Build combines the contract with the riders in force at the clock time.
func Build(c Contract, riders []Rider, clock time.Time) Result {
	latest := LatestPerSeries(riders, clock)
	series := make([]string, 0, len(latest))
	for s := range latest {
		series = append(series, s)
	}
	sort.Strings(series)
	ids := make([]string, 0, len(series))
	var standby int64
	for _, s := range series {
		ids = append(ids, latest[s].ID)
		standby += latest[s].Standby
	}
	return Result{
		Source:   c.ID,
		Riders:   ids,
		Lot:      c.Lot,
		Desk:     c.Desk,
		Cutoff:   c.Cutoff,
		Original: c.Fleet * 12,
		Current:  (c.Fleet + standby) * 12,
	}
}

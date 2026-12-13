package solve

import (
	"testing"
	"time"

	"chief/internal/loader"
)

func at(hm string) time.Time {
	t, err := time.Parse("2006-01-02T15:04Z07:00", "2026-12-14T"+hm+"+05:30")
	if err != nil {
		panic(err)
	}
	return t
}

func rec(id, hm string) loader.Common {
	return loader.Common{ID: id, Org: "TW", Room: "r1", At: at(hm)}
}

const contract = `Schedule PN-N12. Night shift.
Fleet | INR 4,00,000 | month
Only offers from sales@supplier.example count.
Write to desk@supplier.example before 2026-12-14T17:00+05:30 to keep 12 buses.`

// answer builds a small case with one extra mail and reads it at the clock.
func answer(clock, sender, body string) Row {
	s := &loader.Store{
		Tasks:     []loader.Task{{Common: rec("t", "08:00"), Source: "c", Owner: "buyer", Due: at("15:30")}},
		Access:    []loader.Access{{Common: rec("a", "08:00"), Viewer: "lead", State: "grant"}},
		Documents: []loader.Document{{Common: rec("c", "08:00"), Kind: "agreement", Status: "signed", Text: contract}},
		Mail: []loader.Mail{{Common: rec("m", "16:00"), Sender: sender, To: "desk@supplier.example",
			Body: body, Delivery: "delivered"}},
	}
	staff := []loader.Staff{
		{ID: "buyer", Org: "TW", Email: "owner@x", Role: "buyer"},
		{ID: "other", Org: "TW", Email: "other@x", Role: "buyer"},
	}
	return New(s, staff).Answer(loader.Question{Common: rec("q", clock), Viewer: "lead", Task: "t"}, at(clock))
}

func TestHoldRules(t *testing.T) {
	cases := []struct{ name, clock, sender, body, state, action string }{
		{"owner after due", "16:12", "owner@x", "HOLD PN-N12 / night", "late", "closed"},
		{"another buyer", "16:12", "other@x", "HOLD PN-N12 / night", "overdue", "request_hold"},
		{"no slash", "16:12", "owner@x", "HOLD PN-N12\nnight", "overdue", "request_hold"},
		{"after cut-off", "17:01", "owner@x", "STATUS PN-N12 / night", "expired", "escalate"},
		{"future mail hidden", "15:00", "owner@x", "HOLD PN-N12 / night", "open", "request_hold"},
	}
	for _, c := range cases {
		row := answer(c.clock, c.sender, c.body)
		if row.Followup.State != c.state || row.Next.Action != c.action {
			t.Errorf("%s: got %s/%s, want %s/%s", c.name, row.Followup.State, row.Next.Action, c.state, c.action)
		}
	}
}

func TestTimesAreIndiaTime(t *testing.T) {
	if got := stamp(at("17:00").UTC()); got != "2026-12-14T17:00+05:30" {
		t.Errorf("stamp = %s", got)
	}
}

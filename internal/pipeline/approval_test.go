package pipeline

import (
	"testing"

	"chief/internal/loader"
	"chief/internal/price"
)

func TestApprovalAt1612(t *testing.T) {
	c := pilotCase("2026-12-14T16:12+05:30")
	c.Task = loader.Task{Common: loader.Common{ID: "x79d7179279ab", Org: "TW"}}
	c.Policies = []loader.Policy{
		{Common: loader.Common{ID: "xd08f8b22adbc", Org: "TW", At: tm("2026-12-09T22:50+00:00")},
			VP: "x39d0d89b2229", Finance: "xfc80735f88ac", MaxBPS: 600, YearOneLimit: 5800000},
	}
	c.SignOffs = []loader.SignOff{
		// Exception from the other Vikram Shah (not the policy VP): must not count.
		{Common: loader.Common{ID: "x06aa4102b8aa", Org: "TW", At: tm("2026-12-14T15:55+05:30")},
			Quote: "xd45d4a1e193d", By: "xcc1235e0f83d", Decision: "exception"},
		{Common: loader.Common{ID: "x31a1fa36f089", Org: "TW", At: tm("2026-12-14T10:29+00:00")},
			Quote: "xd45d4a1e193d", By: "xfc80735f88ac", Decision: "cleared"},
		{Common: loader.Common{ID: "x89062471f7b3", Org: "TW", At: tm("2026-12-14T10:31+00:00")},
			Quote: "xd45d4a1e193d", By: "x39d0d89b2229", Decision: "hold"},
	}
	c.Chats = []loader.Chat{
		// Pause from the other Vikram Shah (not the policy VP): must not pause.
		{Common: loader.Common{ID: "x1025a8b11c17", Org: "TW", At: tm("2026-12-14T15:58+05:30")},
			Writer: "xcc1235e0f83d", Text: "Pause supplier contact until the audit.", Link: "x79d7179279ab"},
	}
	step := PriceStep{
		Quote:      price.Quote{ID: "xd45d4a1e193d"},
		Found:      true,
		Comparison: price.Comparison{BPS: 1000, YearOne: 5928000},
	}

	res, err := Approval(c, step)
	if err != nil {
		t.Fatal(err)
	}
	if !res.OverLimit {
		t.Error("OverLimit = false, want true (1000 bps > 600, year one 5928000 > 5800000)")
	}
	if res.Cleared {
		t.Error("Cleared = true, want false (VP's latest decision is hold)")
	}
	if res.Paused {
		t.Error("Paused = true, want false (pause came from a Vikram Shah who is not the policy VP)")
	}
}

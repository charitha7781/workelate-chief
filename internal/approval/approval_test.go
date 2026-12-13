package approval

import (
	"testing"
	"time"

	"chief/internal/asof"
)

const (
	pilotTask    = "x79d7179279ab"
	pilotQuote   = "xd45d4a1e193d"
	pilotVP      = "x39d0d89b2229" // the VP named in the latest policy
	pilotWrongVP = "xcc1235e0f83d" // a different Vikram Shah account
	pilotFinance = "xfc80735f88ac"
	pilotPolicy  = "xd08f8b22adbc"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := asof.Parse(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return v
}

func sign(t *testing.T, id, at, by, decision string) SignOff {
	t.Helper()
	return SignOff{ID: id, At: mustTime(t, at), Quote: pilotQuote, By: by, Decision: decision}
}

func pilotPolicies(t *testing.T) []Policy {
	t.Helper()
	return []Policy{
		{ID: "x5225a531eca6", At: mustTime(t, "2026-12-08T10:40+05:30"), VP: pilotWrongVP, Finance: pilotFinance, MaxBPS: 1500, YearOneLimit: 12000000},
		{ID: pilotPolicy, At: mustTime(t, "2026-12-10T04:20+05:30"), VP: pilotVP, Finance: pilotFinance, MaxBPS: 600, YearOneLimit: 5800000},
	}
}

func pilotSignOffs(t *testing.T) []SignOff {
	t.Helper()
	return []SignOff{
		sign(t, "x06aa4102b8aa", "2026-12-14T15:55+05:30", pilotWrongVP, "exception"),
		sign(t, "x31a1fa36f089", "2026-12-14T15:59+05:30", pilotFinance, "cleared"),
		sign(t, "x89062471f7b3", "2026-12-14T16:01+05:30", pilotVP, "hold"),
	}
}

func TestLatestPolicy(t *testing.T) {
	ps := pilotPolicies(t)
	if p, ok := LatestPolicy(ps, mustTime(t, "2026-12-14T16:12+05:30")); !ok || p.ID != pilotPolicy {
		t.Errorf("latest at 4:12 = %q, %v; want %s", p.ID, ok, pilotPolicy)
	}
	if p, ok := LatestPolicy(ps, mustTime(t, "2026-12-09T12:00+05:30")); !ok || p.ID != "x5225a531eca6" {
		t.Errorf("latest on 9 Dec = %q, %v; want the older policy", p.ID, ok)
	}
	if _, ok := LatestPolicy(ps, mustTime(t, "2026-12-07T12:00+05:30")); ok {
		t.Error("a policy was found before any was recorded")
	}
}

func TestPilotAt1612(t *testing.T) {
	clock := mustTime(t, "2026-12-14T16:12+05:30")
	res := Check(pilotPolicies(t)[1], pilotQuote, pilotTask, 1000, 5928000, pilotSignOffs(t), nil, clock)
	if !res.OverLimit {
		t.Error("OverLimit = false, want true")
	}
	if res.Finance != "x31a1fa36f089" {
		t.Errorf("Finance = %q, want x31a1fa36f089", res.Finance)
	}
	// The VP's latest decision is "hold", not "exception", so the price is not cleared.
	if res.VP != "x89062471f7b3" {
		t.Errorf("VP = %q, want x89062471f7b3", res.VP)
	}
	if res.Cleared {
		t.Error("Cleared = true, want false")
	}
	if res.Paused {
		t.Error("Paused = true, want false")
	}
}

func TestPauseFromOtherVPOrOtherDocumentDoesNotCount(t *testing.T) {
	chats := []Chat{
		{ID: "x1025a8b11c17", At: mustTime(t, "2026-12-14T15:58+05:30"), Writer: pilotWrongVP, Link: pilotTask, Text: "Pause supplier contact until the audit."},
		{ID: "xbe71571eb60a", At: mustTime(t, "2026-12-14T15:57+05:30"), Writer: pilotVP, Link: "x7206c8d39369", Text: "Pause supplier contact for this version."},
	}
	res := Check(pilotPolicies(t)[1], pilotQuote, pilotTask, 1000, 5928000, pilotSignOffs(t), chats, mustTime(t, "2026-12-14T16:12+05:30"))
	if res.Paused {
		t.Error("a pause from another VP or on another document was counted")
	}
}

func TestPauseByPolicyVPOnTask(t *testing.T) {
	chats := []Chat{
		{ID: "test-pause", At: mustTime(t, "2026-12-14T16:00+05:30"), Writer: pilotVP, Link: pilotTask, Text: "Pause supplier contact until the audit."},
	}
	res := Check(pilotPolicies(t)[1], pilotQuote, pilotTask, 1000, 5928000, pilotSignOffs(t), chats, mustTime(t, "2026-12-14T16:12+05:30"))
	if !res.Paused || res.Instruction != "test-pause" {
		t.Errorf("Paused = %v, Instruction = %q; want true, test-pause", res.Paused, res.Instruction)
	}
}

func TestOverLimitNeedsException(t *testing.T) {
	clock := mustTime(t, "2026-12-14T16:12+05:30")
	signoffs := []SignOff{
		sign(t, "f1", "2026-12-14T15:59+05:30", pilotFinance, "cleared"),
		sign(t, "v1", "2026-12-14T16:00+05:30", pilotVP, "approved"),
	}
	res := Check(pilotPolicies(t)[1], pilotQuote, pilotTask, 1000, 5928000, signoffs, nil, clock)
	if res.Cleared {
		t.Error("over the limit, an approval (not an exception) cleared the price")
	}
	signoffs = append(signoffs, sign(t, "v2", "2026-12-14T16:05+05:30", pilotVP, "exception"))
	res = Check(pilotPolicies(t)[1], pilotQuote, pilotTask, 1000, 5928000, signoffs, nil, clock)
	if !res.Cleared {
		t.Error("over the limit, Finance cleared plus a VP exception did not clear the price")
	}
}

func TestUnderLimitApprovedClears(t *testing.T) {
	clock := mustTime(t, "2026-12-14T16:12+05:30")
	signoffs := []SignOff{
		sign(t, "f1", "2026-12-14T15:59+05:30", pilotFinance, "cleared"),
		sign(t, "v1", "2026-12-14T16:00+05:30", pilotVP, "approved"),
	}
	res := Check(pilotPolicies(t)[1], pilotQuote, pilotTask, 500, 5000000, signoffs, nil, clock)
	if res.OverLimit {
		t.Error("OverLimit = true for 500 bps and 50,00,000")
	}
	if !res.Cleared {
		t.Error("within the limit, Finance cleared plus VP approved did not clear the price")
	}
}

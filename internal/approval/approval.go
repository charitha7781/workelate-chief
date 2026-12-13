// Package approval checks the room policy, the Finance and VP sign-offs for a quote,
// and whether the VP has paused supplier contact. Chat never approves a price.
package approval

import (
	"strings"
	"time"

	"chief/internal/asof"
)

// Policy is the room's approval rules.
type Policy struct {
	ID           string
	At           time.Time
	VP           string // staff ID of the VP named in the policy
	Finance      string // staff ID of the Finance officer named in the policy
	MaxBPS       int64  // increase limit in basis points
	YearOneLimit int64  // year-one ceiling in whole INR
}

// SignOff is one officer's decision on one quote.
type SignOff struct {
	ID       string
	At       time.Time
	Quote    string
	By       string
	Decision string // "cleared", "approved", "exception" or "hold"
}

// Chat is a message. It can pause supplier contact but never approves a price.
type Chat struct {
	ID     string
	At     time.Time
	Writer string
	Link   string // task ID the message is linked to
	Text   string
}

const pausePrefix = "Pause supplier contact"

// LatestPolicy returns the latest policy recorded by the clock time.
func LatestPolicy(policies []Policy, clock time.Time) (Policy, bool) {
	var best Policy
	found := false
	for _, p := range policies {
		if !asof.Visible(p.At, clock) {
			continue
		}
		if !found || p.At.After(best.At) {
			best, found = p, true
		}
	}
	return best, found
}

// latestSignOff returns the latest decision by one officer on one quote, recorded by the clock time.
func latestSignOff(signoffs []SignOff, quote, by string, clock time.Time) (SignOff, bool) {
	var best SignOff
	found := false
	for _, s := range signoffs {
		if s.Quote != quote || s.By != by || !asof.Visible(s.At, clock) {
			continue
		}
		if !found || s.At.After(best.At) {
			best, found = s, true
		}
	}
	return best, found
}

// pausedBy returns the VP's latest chat on the task, if that chat is a pause instruction.
// Assumption: any later message from the same VP on the same task replaces an earlier pause.
func pausedBy(chats []Chat, vp, task string, clock time.Time) (Chat, bool) {
	var latest Chat
	found := false
	for _, c := range chats {
		if c.Writer != vp || c.Link != task || !asof.Visible(c.At, clock) {
			continue
		}
		if !found || c.At.After(latest.At) {
			latest, found = c, true
		}
	}
	if found && strings.HasPrefix(latest.Text, pausePrefix) {
		return latest, true
	}
	return Chat{}, false
}

// Result is the approval position for one quote at the clock time.
type Result struct {
	Policy      string // policy ID used
	OverLimit   bool
	Finance     string // Finance sign-off ID, or ""
	VP          string // VP sign-off ID, or ""
	Cleared     bool
	Paused      bool
	Instruction string // chat ID of the pause instruction, or ""
}

// Check works out the approval position for a quote.
// Over the limit, only an "exception" from the VP counts. Within it, "approved" also counts.
// Finance must say "cleared" and both votes must be present.
func Check(policy Policy, quote, task string, bps, yearOne int64, signoffs []SignOff, chats []Chat, clock time.Time) Result {
	res := Result{Policy: policy.ID}
	res.OverLimit = bps > policy.MaxBPS || yearOne > policy.YearOneLimit

	fin, hasFin := latestSignOff(signoffs, quote, policy.Finance, clock)
	vp, hasVP := latestSignOff(signoffs, quote, policy.VP, clock)
	if hasFin {
		res.Finance = fin.ID
	}
	if hasVP {
		res.VP = vp.ID
	}
	vpOK := hasVP && (vp.Decision == "exception" || (!res.OverLimit && vp.Decision == "approved"))
	res.Cleared = hasFin && fin.Decision == "cleared" && vpOK

	if c, paused := pausedBy(chats, policy.VP, task, clock); paused {
		res.Paused = true
		res.Instruction = c.ID
	}
	return res
}

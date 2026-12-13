package pipeline

import (
	"fmt"
	"time"

	"chief/internal/approval"
	"chief/internal/loader"
)

// DraftLabel marks every prepared message. Nothing is sent by this program.
const DraftLabel = "Draft, not sent, for human review"

// NextAction is the one step Leena should take now, with a prepared draft for a human to review.
type NextAction struct {
	ActNow          bool
	Recommendation  string
	Person          string
	Action          string
	By              time.Time
	Draft           string
	DraftLabel      string
	Blocked         string
	ReminderKey     string
	ReminderSkipped bool
	CancelReminders bool
}

// Next decides what happens after the follow-up check. The ledger holds reminder keys
// already created, so a replay never creates a second reminder for the same event.
func Next(c *loader.Case, fu FollowUpResult, ap approval.Result, staff []loader.Staff, lot string, ledger map[string]bool) NextAction {
	if fu.Reserved {
		return NextAction{
			ActNow:          false,
			Recommendation:  "The buses are reserved by a valid request. No action is needed.",
			CancelReminders: true,
		}
	}

	person := nameOf(fu.Owner, staff)
	key := fmt.Sprintf("%s|hold-missing|%s|reminder", c.Task.ID, fu.Owner)
	skipped := ledger[key]

	if ap.Paused {
		return NextAction{
			ActNow:          true,
			Recommendation:  "The buses are not reserved, and supplier contact is paused. A human must decide before anyone contacts the supplier.",
			Person:          person,
			Action:          "Decide with the VP whether supplier contact can resume",
			By:              fu.Cutoff,
			Blocked:         "supplier contact is paused by an active instruction",
			ReminderKey:     key,
			ReminderSkipped: skipped,
		}
	}

	return NextAction{
		ActNow:          true,
		Recommendation:  fmt.Sprintf("The buses are not reserved. %s must send the HOLD request to %s before %s.", person, fu.Desk, fu.Cutoff.Format("15:04")),
		Person:          person,
		Action:          "Send the HOLD request (capacity only, no price)",
		By:              fu.Cutoff,
		Draft:           fmt.Sprintf("HOLD %s\nPlease keep the 12 night-shift buses available. Capacity only.", lot),
		DraftLabel:      DraftLabel,
		ReminderKey:     key,
		ReminderSkipped: skipped,
	}
}

func nameOf(id string, staff []loader.Staff) string {
	for _, s := range staff {
		if s.ID == id {
			return s.Name
		}
	}
	return id
}

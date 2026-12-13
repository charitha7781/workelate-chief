package pipeline

import (
	"testing"

	"chief/internal/approval"
)

func pilotFollowUp() FollowUpResult {
	return FollowUpResult{
		Desk:   pilotDesk,
		Cutoff: tm("2026-12-14T17:00+05:30"),
		Owner:  "x3a55a8c76652",
	}
}

func TestNextAt1612AsksArjunForHold(t *testing.T) {
	a := Next(followUpCase(), pilotFollowUp(), approval.Result{}, pilotStaff(), "PN-N12", map[string]bool{})
	if !a.ActNow {
		t.Error("ActNow = false, want true")
	}
	if a.Person != "Arjun Mehta" {
		t.Errorf("person = %q, want Arjun Mehta", a.Person)
	}
	if !a.By.Equal(tm("2026-12-14T17:00+05:30")) {
		t.Errorf("by = %v, want the 17:00 cut-off", a.By)
	}
	if a.DraftLabel != DraftLabel || a.Draft == "" {
		t.Error("expected a labelled draft")
	}
	if a.ReminderKey == "" || a.ReminderSkipped {
		t.Errorf("reminder key %q skipped=%v, want a new key", a.ReminderKey, a.ReminderSkipped)
	}
}

func TestNextReplaySkipsDuplicateReminder(t *testing.T) {
	first := Next(followUpCase(), pilotFollowUp(), approval.Result{}, pilotStaff(), "PN-N12", map[string]bool{})
	ledger := map[string]bool{first.ReminderKey: true}
	again := Next(followUpCase(), pilotFollowUp(), approval.Result{}, pilotStaff(), "PN-N12", ledger)
	if !again.ReminderSkipped {
		t.Error("the same event was not recognised as a duplicate")
	}
}

func TestNextPausedBlocksDraft(t *testing.T) {
	a := Next(followUpCase(), pilotFollowUp(), approval.Result{Paused: true}, pilotStaff(), "PN-N12", map[string]bool{})
	if a.Draft != "" {
		t.Error("a draft was prepared while supplier contact is paused")
	}
	if a.Blocked == "" {
		t.Error("the pause was not flagged")
	}
}

func TestNextReservedNeedsNoAction(t *testing.T) {
	fu := pilotFollowUp()
	fu.Reserved = true
	a := Next(followUpCase(), fu, approval.Result{}, pilotStaff(), "PN-N12", map[string]bool{})
	if a.ActNow || !a.CancelReminders || a.Draft != "" {
		t.Errorf("reserved buses should need no action, got %+v", a)
	}
}

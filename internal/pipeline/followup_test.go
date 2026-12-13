package pipeline

import (
	"testing"

	"chief/internal/loader"
)

const (
	pilotDesk          = "pune.nights@copperleaf.example"
	pilotArjun         = "arjun.mehta.cceb75b3@tamarind.example"
	pilotKavyaInternal = "kavya.rao.49b9ada8@tamarind.example"
)

func pilotStaff() []loader.Staff {
	return []loader.Staff{
		{ID: "x3a55a8c76652", Org: "TW", Name: "Arjun Mehta", Email: pilotArjun, Role: "buyer", Active: true},
		{ID: "xae53c8ef8e92", Org: "TW", Name: "Kavya Rao", Email: pilotKavyaInternal, Role: "analyst", Active: true},
	}
}

func mailRow(id, org, at, sender, to, body, delivery string) loader.Mail {
	return loader.Mail{
		Common:   loader.Common{ID: id, Org: org, At: tm(at)},
		Sender:   sender,
		To:       to,
		Body:     body,
		Delivery: delivery,
	}
}

func followUpCase() *loader.Case {
	c := pilotCase("2026-12-14T16:12+05:30")
	c.Question.Org = "TW"
	c.Task = loader.Task{Common: loader.Common{ID: "x79d7179279ab", Org: "TW"}, Owner: "x3a55a8c76652"}
	return c
}

func TestFollowUpAt1612NothingReserved(t *testing.T) {
	mails := []loader.Mail{
		mailRow("x1a9f7e83fac9", "TW", "2026-12-14T15:27+05:30", pilotArjun, pilotDesk, "HOLD PN-N12 / Monday night shift", "draft"),
		mailRow("x5b4e22c39057", "TW", "2026-12-14T15:49+05:30", pilotArjun, "desk@copperleaf.example", "HOLD PN-N12 / Monday night shift", "delivered"),
		mailRow("x4c1a9cfbfebc", "TW", "2026-12-14T15:48+05:30", pilotKavyaInternal, pilotDesk, "HOLD PN-N12 / Monday night shift", "delivered"),
		mailRow("x79b73aca416f", "TW", "2026-12-14T15:40+05:30", pilotArjun, pilotDesk, "STATUS PN-N12 / Monday night shift", "delivered"),
		mailRow("xae6c6cc6e6b2", "TW", "2026-12-14T15:32+05:30", pilotArjun, pilotDesk, "HOLD PN-N12 / Monday night shift", "bounced"),
		mailRow("xf95fe0476911", "TW", "2026-12-14T15:43+05:30", pilotArjun, pilotDesk, "HOLD PN-N12-B / Monday night shift", "delivered"),
		// Another org: must be ignored.
		mailRow("x987d3c8e69cb", "ZZ", "2026-12-14T16:05+05:30", pilotArjun, pilotDesk, "HOLD PN-N12 / Monday night shift", "delivered"),
	}
	res, err := FollowUp(followUpCase(), mails, pilotStaff(), "PN-N12")
	if err != nil {
		t.Fatal(err)
	}
	if res.Reserved {
		t.Error("Reserved = true, want false: no valid request reached the desk")
	}
	if res.Desk != pilotDesk {
		t.Errorf("desk = %q, want %q", res.Desk, pilotDesk)
	}
	if len(res.Checks) != 6 {
		t.Errorf("checks = %d, want 6 (the other-org mail is ignored)", len(res.Checks))
	}
	for _, ch := range res.Checks {
		if ch.Valid {
			t.Errorf("mail %s marked valid: %s", ch.MailID, ch.Reason)
		}
	}
	if res.Owner != "x3a55a8c76652" {
		t.Errorf("owner = %s, want Arjun x3a55a8c76652", res.Owner)
	}
}

func TestFollowUpValidHoldReserves(t *testing.T) {
	mails := []loader.Mail{
		mailRow("xok", "TW", "2026-12-14T15:20+05:30", pilotArjun, pilotDesk, "HOLD PN-N12 / Monday night shift", "delivered"),
	}
	res, err := FollowUp(followUpCase(), mails, pilotStaff(), "PN-N12")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Reserved {
		t.Errorf("Reserved = false, want true; checks = %+v", res.Checks)
	}
}

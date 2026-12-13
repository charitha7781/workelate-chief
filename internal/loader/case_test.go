package loader

import (
	"testing"
	"time"

	"chief/internal/asof"
)

// ts parses a fixed timestamp for the in-memory fixtures.
func ts(s string) time.Time {
	v, err := asof.Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

func caseStore() *Store {
	return &Store{
		Documents: []Document{
			{Common: Common{ID: "c1", Org: "TW", At: ts("2026-12-10T10:00+05:30")}, Kind: "agreement"},
			{Common: Common{ID: "r1", Org: "TW", At: ts("2026-12-10T11:00+05:30")}, Kind: "amendment", Parent: "c1"},
			{Common: Common{ID: "x9", Org: "OTHER", At: ts("2026-12-10T11:00+05:30")}, Kind: "amendment", Parent: "c1"},
		},
		Tasks: []Task{
			{Common: Common{ID: "t1", Org: "TW", At: ts("2026-12-11T22:00+05:30")}, Source: "c1"},
		},
		Chats: []Chat{
			{Common: Common{ID: "m1", Org: "TW", At: ts("2026-12-14T15:42+05:30")}, Link: "t1"},
			{Common: Common{ID: "m2", Org: "TW", At: ts("2026-12-14T16:20+05:30")}, Link: "t1"},
			{Common: Common{ID: "m3", Org: "TW", At: ts("2026-12-14T15:42+05:30")}, Link: "other"},
		},
	}
}

func caseQuestions() []Question {
	return []Question{
		{Common: Common{ID: "q1", Org: "TW", At: ts("2026-12-14T16:12+05:30")}, Viewer: "v1", Task: "t1"},
	}
}

func TestOpenCutsRecordsAtClock(t *testing.T) {
	c, err := Open(caseStore(), caseQuestions(), "q1", mustTime(t, "2026-12-14T16:12+05:30"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Contract.ID != "c1" {
		t.Errorf("contract = %s, want c1", c.Contract.ID)
	}
	if len(c.Riders) != 1 || c.Riders[0].ID != "r1" {
		t.Errorf("riders = %+v, want only r1 (x9 is another org)", c.Riders)
	}
	if len(c.Chats) != 1 || c.Chats[0].ID != "m1" {
		t.Errorf("chats at 16:12 = %+v, want only m1 (m2 is at 16:20)", c.Chats)
	}
}

func TestOpenRejectsQuestionAfterClock(t *testing.T) {
	if _, err := Open(caseStore(), caseQuestions(), "q1", mustTime(t, "2026-12-14T15:00+05:30")); err == nil {
		t.Error("a question asked after the clock was accepted")
	}
}

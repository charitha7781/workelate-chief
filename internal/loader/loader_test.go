package loader

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"chief/internal/asof"
)

// fixtures are rows copied from the dataset, one per table.
var fixtures = map[string]string{
	"documents": `{"id":"x3f5e40bb9cb4","org":"TW","room":"room99a855ccb20e","at":"2026-12-14T15:49+05:30","kind":"quotation","title":"Solway Shuttle / Renewal FINAL r8","author":null,"docket":"file1c617d14b72e","parent":"xa03834862cc5","status":"issued","effective":"2026-12-14T15:49+05:30","text":"Tariff letter lote5d1062f28ba. Quoted separately.\nFleet | INR 4,76,000 | month","revision":8,"lot":"lote5d1062f28ba","access_ends":null}`,
	"tasks":     `{"id":"x7c0560a1f58d","org":"TW","room":"room6a3a45c4af33","at":"2026-12-12T09:40+05:30","source":"x4013bc952895","origin":"xddb56f3891f2","owner":"x4029fc317744","due":"2026-12-14T15:30+05:30","title":"Finish the comparison sheet","summary":"Use latest signed terms for Finance."}`,
	"policy":    `{"id":"x2bdf386eb5e3","org":"TW","room":"roomcd11c234fd7c","at":"2026-12-08T05:10+00:00","vp":"xb09cc2c0c670","finance":"x8cf2b3961eea","max_bps":1500,"year_one_limit":12000000,"note":"Old delegation."}`,
	"signoffs":  `{"id":"x35af142c3305","org":"TW","room":"room70533a11cebf","at":"2026-12-14T11:40+05:30","quote":"x47d9236d51ab","by":"x39d0d89b2229","decision":"exception"}`,
	"chat":      `{"id":"xfc0946c44456","org":"TW","room":"room70533a11cebf","at":"2026-12-14T10:32+00:00","writer":"x3a55a8c76652","text":"I thought someone else had sent the reply. Can you check Sent?","link":"x7a7c86da89b4"}`,
	"mail":      `{"id":"xfa88a9ed388b","org":"TW","room":"room70533a11cebf","at":"2026-12-14T10:18+00:00","thread":"m8a906dcf6b9c","sender":"kavya.rao.49b9ada8@tamarind.example","to":"desk.68738f@copperleaf.example","subject":"Re: Please confirm","body":"HOLD lotd5dc9a782fe0 / Monday night shift\nKavya, please see the attached reference.","delivery":"delivered","files":["x3eaab173f307"]}`,
	"handoffs":  `{"id":"x7612eb6b5379","org":"TW","room":"roomcd11c234fd7c","at":"2026-12-14T15:45+05:30","task":"xcfb33983cf9c","to":"xd804dcd1dbae","status":"proposed"}`,
	"reminders": `{"id":"xd261f6a23d9b","org":"TW","room":"room70533a11cebf","at":"2026-12-14T11:14+00:00","task":"x7a7c86da89b4","owner":"xaa10b75e30fd","due":"2026-12-14T16:00+05:30","status":"closed"}`,
	"access":    `{"id":"x8c1eff094cf9","org":"TW","room":"room2173ab428ef3","at":"2026-12-14T15:40+05:30","viewer":"x2cbf992fe55b","state":"revoke"}`,
}

func writeFixtures(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, line := range fixtures {
		if err := os.WriteFile(filepath.Join(dir, name+".jsonl"), []byte(line+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := asof.Parse(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return v
}

func TestLoadReadsEveryTable(t *testing.T) {
	s, err := Load(writeFixtures(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Documents) != 1 || s.Documents[0].Lot != "lote5d1062f28ba" || s.Documents[0].Revision != 8 {
		t.Errorf("documents = %+v", s.Documents)
	}
	if s.Documents[0].AccessEnds != nil {
		t.Error("access_ends null should load as nil")
	}
	if len(s.Tasks) != 1 || s.Tasks[0].Owner != "x4029fc317744" {
		t.Errorf("tasks = %+v", s.Tasks)
	}
	if len(s.Policies) != 1 || s.Policies[0].MaxBPS != 1500 || s.Policies[0].VP != "xb09cc2c0c670" {
		t.Errorf("policies = %+v", s.Policies)
	}
	if len(s.SignOffs) != 1 || s.SignOffs[0].Decision != "exception" {
		t.Errorf("signoffs = %+v", s.SignOffs)
	}
	if len(s.Chats) != 1 || s.Chats[0].Writer != "x3a55a8c76652" {
		t.Errorf("chats = %+v", s.Chats)
	}
	if len(s.Mail) != 1 || len(s.Mail[0].Files) != 1 || s.Mail[0].Delivery != "delivered" {
		t.Errorf("mail = %+v", s.Mail)
	}
	if len(s.Handoffs) != 1 || s.Handoffs[0].Status != "proposed" {
		t.Errorf("handoffs = %+v", s.Handoffs)
	}
	if len(s.Reminders) != 1 || s.Reminders[0].Status != "closed" {
		t.Errorf("reminders = %+v", s.Reminders)
	}
	if len(s.Access) != 1 || s.Access[0].State != "revoke" {
		t.Errorf("access = %+v", s.Access)
	}
}

func TestMixedOffsetsAreTheSameInstant(t *testing.T) {
	s, err := Load(writeFixtures(t))
	if err != nil {
		t.Fatal(err)
	}
	// 05:10 UTC is 10:40 India time: the same instant.
	if want := mustTime(t, "2026-12-08T10:40+05:30"); !s.Policies[0].At.Equal(want) {
		t.Errorf("policy at = %v, want %v", s.Policies[0].At, want)
	}
	if want := mustTime(t, "2026-12-14T16:00+05:30"); !s.Reminders[0].Due.Equal(want) {
		t.Errorf("reminder due = %v, want %v", s.Reminders[0].Due, want)
	}
}

func TestMissingTableFails(t *testing.T) {
	dir := writeFixtures(t)
	_ = os.Remove(filepath.Join(dir, "chat.jsonl"))
	if _, err := Load(dir); err == nil {
		t.Error("a missing table was accepted")
	}
}

func TestBadTimeFails(t *testing.T) {
	dir := writeFixtures(t)
	bad := `{"id":"x1","org":"TW","room":"r","at":"not a time","vp":"v","finance":"f","max_bps":1,"year_one_limit":1,"note":""}`
	if err := os.WriteFile(filepath.Join(dir, "policy.jsonl"), []byte(bad+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Error("a bad timestamp was accepted")
	}
}

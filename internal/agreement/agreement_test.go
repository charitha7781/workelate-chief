package agreement

import (
	"fmt"
	"testing"
	"time"

	"chief/internal/asof"
)

const pilotContract = `Pune / Copperleaf Coaches / Night shift renewal
Schedule PN-N12. Service for the night shift. Signed by both parties.
Fleet | INR 4,00,000 | month
Refundable deposit | INR 1,25,000 | once
Ten scheduled vehicles. Standby capacity is priced in the signed riders.
Only offers from kavya.rao@copperleaf.example count.
Write to pune.nights@copperleaf.example before 2026-12-14T17:00+05:30 to keep 12 buses available until 2026-12-15T17:00+05:30. Only the assigned buyer or procurement lead can exercise this option. Use HOLD followed by the schedule code. This only reserves capacity. A price change requires separate signatures. A draft or delivery failure has no effect.`

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := asof.Parse(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return v
}

func riderText(standby string) string {
	return fmt.Sprintf("Change B. Replace earlier copies of this rider.\nStandby vehicles | INR %s | month\nOne-time fit-out | INR 45,000 | once", standby)
}

func mustRider(t *testing.T, id, series, status, at, effective, text string) Rider {
	t.Helper()
	r, err := ParseRider(id, "xe0bab9171b00", series, status, at, effective, text)
	if err != nil {
		t.Fatalf("rider %s: %v", id, err)
	}
	return r
}

// pilotRiders are the Pune riders as stored in the dataset.
func pilotRiders(t *testing.T) []Rider {
	t.Helper()
	return []Rider{
		mustRider(t, "x751fa1968344", "B", "signed", "2026-12-10T17:40+05:30", "2026-12-11T05:20+05:30", riderText("60,000")),
		mustRider(t, "xf193cf1f065f", "B", "signed", "2026-12-11T22:00+05:30", "2026-12-13T07:20+05:30", riderText("40,000")),
		mustRider(t, "x2b8877701fcd", "B", "draft", "2026-12-13T15:40+05:30", "2026-12-13T07:20+05:30", riderText("75,000")),
		mustRider(t, "xe6e09bfb391c", "F", "signed", "2026-12-13T17:20+05:30", "2027-01-01T01:20+05:30", riderText("80,000")),
	}
}

func TestParseINR(t *testing.T) {
	cases := map[string]int64{"4,00,000": 400000, "50,40,000": 5040000, "1,80,000": 180000, "9,500": 9500}
	for in, want := range cases {
		got, err := ParseINR(in)
		if err != nil || got != want {
			t.Errorf("ParseINR(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	if _, err := ParseINR("four lakh"); err == nil {
		t.Error("ParseINR accepted a non-numeric amount")
	}
}

func TestParseLine(t *testing.T) {
	l, ok := ParseLine("Fleet | INR 4,75,200 | month")
	if !ok || l.Name != "Fleet" || l.Amount != 475200 || l.Term != "month" {
		t.Fatalf("ParseLine fleet = %+v, %v", l, ok)
	}
	if _, ok := ParseLine("Tariff letter PN-N12. Quoted separately."); ok {
		t.Error("prose parsed as a price line")
	}
}

func TestParseContract(t *testing.T) {
	c, err := ParseContract("xe0bab9171b00", pilotContract)
	if err != nil {
		t.Fatal(err)
	}
	if c.Lot != "PN-N12" || c.Desk != "pune.nights@copperleaf.example" || c.Fleet != 400000 {
		t.Errorf("contract = %+v", c)
	}
	if want := mustTime(t, "2026-12-14T17:00+05:30"); !c.Cutoff.Equal(want) {
		t.Errorf("cut-off = %v, want %v", c.Cutoff, want)
	}
}

func TestLatestPerSeries(t *testing.T) {
	cases := []struct {
		clock string
		want  map[string]string
	}{
		// At 4:12 pm the 40,000 rider is in force; the draft and the 2027 rider are not.
		{"2026-12-14T16:12+05:30", map[string]string{"B": "xf193cf1f065f"}},
		// Before the 40,000 rider is recorded, the 60,000 rider is the latest in force.
		{"2026-12-11T06:00+05:30", map[string]string{"B": "x751fa1968344"}},
		// Before any rider takes effect, nothing is in force.
		{"2026-12-11T05:00+05:30", map[string]string{}},
	}
	for _, c := range cases {
		got := LatestPerSeries(pilotRiders(t), mustTime(t, c.clock))
		if len(got) != len(c.want) {
			t.Errorf("at %s: got %d series, want %d", c.clock, len(got), len(c.want))
			continue
		}
		for series, id := range c.want {
			if got[series].ID != id {
				t.Errorf("at %s: series %s = %q, want %q", c.clock, series, got[series].ID, id)
			}
		}
	}
}

func TestBuildAt1612(t *testing.T) {
	c, err := ParseContract("xe0bab9171b00", pilotContract)
	if err != nil {
		t.Fatal(err)
	}
	res := Build(c, pilotRiders(t), mustTime(t, "2026-12-14T16:12+05:30"))
	if res.Lot != "PN-N12" || res.Desk != "pune.nights@copperleaf.example" {
		t.Errorf("lot or desk = %q, %q", res.Lot, res.Desk)
	}
	if len(res.Riders) != 1 || res.Riders[0] != "xf193cf1f065f" {
		t.Errorf("riders = %v, want [xf193cf1f065f]", res.Riders)
	}
	if res.Original != 4800000 {
		t.Errorf("original = %d, want 4800000", res.Original)
	}
	if res.Current != 5280000 {
		t.Errorf("current = %d, want 5280000", res.Current)
	}
}

func TestBuildAt1106(t *testing.T) {
	c, err := ParseContract("xe0bab9171b00", pilotContract)
	if err != nil {
		t.Fatal(err)
	}
	res := Build(c, pilotRiders(t), mustTime(t, "2026-12-11T06:00+05:30"))
	if len(res.Riders) != 1 || res.Riders[0] != "x751fa1968344" {
		t.Errorf("riders = %v, want [x751fa1968344]", res.Riders)
	}
	if res.Current != 5520000 {
		t.Errorf("current = %d, want 5520000", res.Current)
	}
}

package pipeline

import (
	"testing"
	"time"

	"chief/internal/asof"
	"chief/internal/loader"
)

func tm(s string) time.Time {
	v, err := asof.Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

const pilotContractText = "Pune / Copperleaf Coaches / Night shift renewal\n" +
	"Schedule PN-N12. Service for the night shift. Signed by both parties.\n" +
	"Fleet | INR 4,00,000 | month\n" +
	"Refundable deposit | INR 1,25,000 | once\n" +
	"Ten scheduled vehicles. Standby capacity is priced in the signed riders.\n" +
	"Only offers from kavya.rao@copperleaf.example count.\n" +
	"Write to pune.nights@copperleaf.example before 2026-12-14T17:00+05:30 to keep 12 buses available until 2026-12-15T17:00+05:30. Only the assigned buyer or procurement lead can exercise this option. Use HOLD followed by the schedule code. This only reserves capacity. A price change requires separate signatures. A draft or delivery failure has no effect."

func riderText(standby string) string {
	return "Change B. Replace earlier copies of this rider. Two standby buses for the Pune night shift.\n" +
		"Standby vehicles | INR " + standby + " | month\n" +
		"One-time fit-out | INR 45,000 | once"
}

func rider(id, series, status, at, eff, text string) loader.Document {
	return loader.Document{
		Common:    loader.Common{ID: id, Org: "TW", At: tm(at)},
		Kind:      "amendment",
		Parent:    "xe0bab9171b00",
		Status:    status,
		Effective: tm(eff),
		Text:      text,
		Series:    series,
	}
}

func pilotCase(clock string, riders ...loader.Document) *loader.Case {
	return &loader.Case{
		Clock: tm(clock),
		Contract: loader.Document{
			Common: loader.Common{ID: "xe0bab9171b00", Org: "TW", At: tm("2026-08-09T14:40+05:30")},
			Kind:   "agreement",
			Status: "signed",
			Text:   pilotContractText,
		},
		Riders: riders,
	}
}

func TestAgreementAt1612(t *testing.T) {
	c := pilotCase("2026-12-14T16:12+05:30",
		rider("xf193cf1f065f", "B", "signed", "2026-12-11T22:00+05:30", "2026-12-13T07:20+05:30", riderText("40,000")),
		rider("x751fa1968344", "B", "signed", "2026-12-10T17:40+05:30", "2026-12-11T05:20+05:30", riderText("60,000")),
		rider("x2b8877701fcd", "B", "draft", "2026-12-13T15:40+05:30", "2026-12-13T07:20+05:30", riderText("75,000")),
		rider("xe6e09bfb391c", "F", "signed", "2026-12-13T17:20+05:30", "2027-01-01T01:20+05:30", riderText("80,000")),
	)
	res, err := Agreement(c)
	if err != nil {
		t.Fatal(err)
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
	if res.Lot != "PN-N12" {
		t.Errorf("lot = %q, want PN-N12", res.Lot)
	}
	if res.Desk != "pune.nights@copperleaf.example" {
		t.Errorf("desk = %q", res.Desk)
	}
}

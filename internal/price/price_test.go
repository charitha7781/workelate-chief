package price

import (
	"testing"
	"time"

	"chief/internal/asof"
)

const pilotParent = "xe0bab9171b00"

// r2 is the valid quote at 4:12 pm.
const quoteR2 = `Tariff letter PN-N12. Quoted separately. Prices exclude taxes. Service is for twelve months. The dispatch team will be staffed seven days a week. This line is mandatory. Mobilisation is payable once at the start. Tracking is optional.
Refundable deposit | INR 1,80,000 | once
Dispatch | INR 8,800 | month
Optional GPS | INR 9,500 | month
Fleet | INR 4,75,200 | month
Mobilisation | INR 1,20,000 | once`

// r1 is an earlier revision that prices fleet yearly.
const quoteR1 = `Tariff letter PN-N12. Quoted separately. Prices exclude taxes. Service is for twelve months.
Optional GPS | INR 9,500 | month
Refundable deposit | INR 1,80,000 | once
Mobilisation | INR 1,80,000 | once
Fleet | INR 57,60,000 | year
Dispatch | INR 18,000 | month`

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := asof.Parse(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return v
}

func TestRoundDiv(t *testing.T) {
	cases := []struct{ num, den, want int64 }{
		{1, 2, 1},   // 0.5 rounds away from zero
		{-1, 2, -1}, // -0.5 rounds away from zero
		{3, 10, 0},  // 0.3 rounds down
		{5, 10, 1},  // 0.5 rounds up
		{1000, 1, 1000},
	}
	for _, c := range cases {
		if got := roundDiv(c.num, c.den); got != c.want {
			t.Errorf("roundDiv(%d, %d) = %d, want %d", c.num, c.den, got, c.want)
		}
	}
}

func TestCompareR2(t *testing.T) {
	q := Quote{Text: quoteR2}
	got, err := Compare(q, 5280000)
	if err != nil {
		t.Fatal(err)
	}
	if got.QuoteAnnual != 5808000 {
		t.Errorf("quote annual = %d, want 5808000", got.QuoteAnnual)
	}
	if got.Increase != 528000 {
		t.Errorf("increase = %d, want 528000", got.Increase)
	}
	if got.BPS != 1000 {
		t.Errorf("bps = %d, want 1000", got.BPS)
	}
	if got.YearOne != 5928000 {
		t.Errorf("year one = %d, want 5928000", got.YearOne)
	}
}

func TestRecurringKeepsYearlyAsPrinted(t *testing.T) {
	got, err := RecurringAnnual(quoteR1)
	if err != nil {
		t.Fatal(err)
	}
	// Fleet 57,60,000 a year as printed, plus Dispatch 18,000 x 12.
	if got != 5976000 {
		t.Errorf("recurring = %d, want 5976000", got)
	}
}

func TestRecurringNeedsDispatch(t *testing.T) {
	if _, err := RecurringAnnual("Fleet | INR 4,00,000 | month"); err == nil {
		t.Error("quote without Dispatch was accepted")
	}
}

func TestCompareRejectsZeroCurrent(t *testing.T) {
	if _, err := Compare(Quote{Text: quoteR2}, 0); err == nil {
		t.Error("zero current cost was accepted")
	}
}

func TestLatestAt1612(t *testing.T) {
	clock := mustTime(t, "2026-12-14T16:12+05:30")
	quotes := []Quote{
		{ID: "r1", Parent: pilotParent, Lot: "PN-N12", Revision: 1, Status: "issued", At: mustTime(t, "2026-12-13T00:35+05:30"), Effective: mustTime(t, "2026-12-13T00:35+05:30"), FromSupplier: true, Text: quoteR1},
		{ID: "r2", Parent: pilotParent, Lot: "PN-N12", Revision: 2, Status: "issued", At: mustTime(t, "2026-12-14T12:50+05:30"), Effective: mustTime(t, "2026-12-14T12:50+05:30"), FromSupplier: true, Text: quoteR2},
		{ID: "r3", Parent: pilotParent, Lot: "PN-N12", Revision: 3, Status: "issued", At: mustTime(t, "2026-12-14T16:26+05:30"), Effective: mustTime(t, "2026-12-14T16:26+05:30"), FromSupplier: true, Text: quoteR2},
		{ID: "r5", Parent: pilotParent, Lot: "PN-N12", Revision: 5, Status: "issued", At: mustTime(t, "2026-12-14T15:35+05:30"), Effective: mustTime(t, "2026-12-14T15:35+05:30"), FromSupplier: false, Text: quoteR2},
		{ID: "r6", Parent: pilotParent, Lot: "PN-N12-B", Revision: 6, Status: "issued", At: mustTime(t, "2026-12-14T15:42+05:30"), Effective: mustTime(t, "2026-12-14T15:42+05:30"), FromSupplier: true, Text: quoteR2},
		{ID: "r7", Parent: pilotParent, Lot: "PN-N12", Revision: 7, Status: "draft", At: mustTime(t, "2026-12-14T15:48+05:30"), Effective: mustTime(t, "2026-12-14T15:48+05:30"), FromSupplier: true, Text: quoteR2},
		{ID: "r8", Parent: pilotParent, Lot: "PN-N12", Revision: 8, Status: "issued", At: mustTime(t, "2026-12-14T15:49+05:30"), Effective: mustTime(t, "2026-12-14T15:49+05:30"), FromSupplier: false, Text: quoteR2},
	}
	got, ok := Latest(quotes, pilotParent, "PN-N12", clock)
	if !ok || got.ID != "r2" {
		t.Errorf("latest at 4:12 = %q, %v; want r2", got.ID, ok)
	}
}

func TestLatestSkipsBlockedQuote(t *testing.T) {
	clock := mustTime(t, "2026-12-14T16:12+05:30")
	expired := mustTime(t, "2026-12-14T16:00+05:30")
	quotes := []Quote{
		{ID: "r1", Parent: pilotParent, Lot: "PN-N12", Revision: 1, Status: "issued", At: mustTime(t, "2026-12-13T00:35+05:30"), Effective: mustTime(t, "2026-12-13T00:35+05:30"), FromSupplier: true, Text: quoteR1},
		{ID: "r2", Parent: pilotParent, Lot: "PN-N12", Revision: 2, Status: "issued", At: mustTime(t, "2026-12-14T12:50+05:30"), Effective: mustTime(t, "2026-12-14T12:50+05:30"), AccessEnds: &expired, FromSupplier: true, Text: quoteR2},
	}
	got, ok := Latest(quotes, pilotParent, "PN-N12", clock)
	if !ok || got.ID != "r1" {
		t.Errorf("latest with r2 blocked = %q, %v; want r1", got.ID, ok)
	}
}

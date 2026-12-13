package pipeline

import (
	"testing"

	"chief/internal/agreement"
	"chief/internal/loader"
)

const pilotR2Text = "Tariff letter PN-N12. Quoted separately. Prices exclude taxes. Service is for twelve months. " +
	"The dispatch team will be staffed seven days a week. This line is mandatory. " +
	"Mobilisation is payable once at the start. Tracking is optional.\n" +
	"Refundable deposit | INR 1,80,000 | once\n" +
	"Dispatch | INR 8,800 | month\n" +
	"Optional GPS | INR 9,500 | month\n" +
	"Fleet | INR 4,75,200 | month\n" +
	"Mobilisation | INR 1,20,000 | once"

const pilotR8Text = "Tariff letter PN-N12. Quoted separately. Prices exclude taxes. Service is for twelve months.\n" +
	"Mobilisation | INR 0 | once\n" +
	"Refundable deposit | INR 1,80,000 | once\n" +
	"Fleet | INR 4,36,000 | month\n" +
	"Optional GPS | INR 9,500 | month\n" +
	"Dispatch | INR 0 | month"

func quote(id string, rev int, status, eff, text string) loader.Document {
	return loader.Document{
		Common:    loader.Common{ID: id, Org: "TW", At: tm(eff)},
		Kind:      "quotation",
		Parent:    "xe0bab9171b00",
		Status:    status,
		Effective: tm(eff),
		Text:      text,
		Lot:       "PN-N12",
		Revision:  rev,
	}
}

func TestPriceAt1612UsesSupplierQuoteR2(t *testing.T) {
	c := pilotCase("2026-12-14T16:12+05:30")
	c.Question.Org = "TW"
	c.Quotes = []loader.Document{
		quote("xd45d4a1e193d", 2, "issued", "2026-12-14T12:50+05:30", pilotR2Text),
		// Revision 8 has no mail from the supplier, so it must not win.
		quote("x1620943281ba", 8, "issued", "2026-12-14T15:49+05:30", pilotR8Text),
	}
	mails := []loader.Mail{
		{Common: loader.Common{ID: "x644f190f879f", Org: "TW", At: tm("2026-12-14T12:55+05:30")},
			Sender: "kavya.rao@copperleaf.example", Delivery: "received", Files: []string{"xd45d4a1e193d"}},
		{Common: loader.Common{ID: "x4c1a9cfbfebc", Org: "TW", At: tm("2026-12-14T15:48+05:30")},
			Sender: "kavya.rao.49b9ada8@tamarind.example", Delivery: "delivered", Files: []string{"xd45d4a1e193d"}},
	}
	step, err := Price(c, mails, agreement.Result{Lot: "PN-N12", Current: 5280000})
	if err != nil {
		t.Fatal(err)
	}
	if !step.Found || step.Quote.ID != "xd45d4a1e193d" {
		t.Fatalf("quote = %s found=%v, want xd45d4a1e193d", step.Quote.ID, step.Found)
	}
	if step.Comparison.QuoteAnnual != 5808000 {
		t.Errorf("quote annual = %d, want 5808000", step.Comparison.QuoteAnnual)
	}
	if step.Comparison.Increase != 528000 {
		t.Errorf("increase = %d, want 528000", step.Comparison.Increase)
	}
	if step.Comparison.BPS != 1000 {
		t.Errorf("bps = %d, want 1000", step.Comparison.BPS)
	}
	if step.Comparison.YearOne != 5928000 {
		t.Errorf("year one = %d, want 5928000", step.Comparison.YearOne)
	}
}

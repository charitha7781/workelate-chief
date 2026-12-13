package pipeline

import (
	"fmt"
	"regexp"
	"time"

	"chief/internal/agreement"
	"chief/internal/loader"
	"chief/internal/price"
)

var supplierPattern = regexp.MustCompile(`Only offers from (\S+) count\.`)

// SupplierAddress reads the one sender whose offers count, from the contract text.
func SupplierAddress(contractText string) (string, error) {
	m := supplierPattern.FindStringSubmatch(contractText)
	if m == nil {
		return "", fmt.Errorf("contract has no supplier rule")
	}
	return m[1], nil
}

// fromSupplier is true when the supplier sent the quote as a received mail at or before the clock.
func fromSupplier(quoteID, supplier, org string, mails []loader.Mail, clock time.Time) bool {
	for _, m := range mails {
		if m.Org != org || m.At.After(clock) {
			continue
		}
		if m.Sender != supplier || m.Delivery != "received" {
			continue
		}
		for _, f := range m.Files {
			if f == quoteID {
				return true
			}
		}
	}
	return false
}

// PriceStep is the chosen quote and its comparison with the current price.
type PriceStep struct {
	Quote      price.Quote
	Found      bool
	Comparison price.Comparison
}

// Price picks the latest valid quote for the contract's lot and compares it
// with the current yearly cost from the agreement step.
func Price(c *loader.Case, mails []loader.Mail, contract agreement.Result) (PriceStep, error) {
	supplier, err := SupplierAddress(c.Contract.Text)
	if err != nil {
		return PriceStep{}, err
	}
	quotes := make([]price.Quote, 0, len(c.Quotes))
	for _, d := range c.Quotes {
		quotes = append(quotes, price.Quote{
			ID:           d.ID,
			Parent:       d.Parent,
			Lot:          d.Lot,
			Revision:     d.Revision,
			Status:       d.Status,
			At:           d.At,
			Effective:    d.Effective,
			AccessEnds:   d.AccessEnds,
			FromSupplier: fromSupplier(d.ID, supplier, c.Question.Org, mails, c.Clock),
			Text:         d.Text,
		})
	}
	q, ok := price.Latest(quotes, c.Contract.ID, contract.Lot, c.Clock)
	step := PriceStep{Quote: q, Found: ok}
	if !ok {
		return step, nil
	}
	cmp, err := price.Compare(q, contract.Current)
	if err != nil {
		return step, fmt.Errorf("compare %s: %w", q.ID, err)
	}
	step.Comparison = cmp
	return step, nil
}

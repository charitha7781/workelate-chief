// Package pipeline connects one loaded case to the rule packages.
package pipeline

import (
	"fmt"
	"time"

	"chief/internal/agreement"
	"chief/internal/loader"
)

// stampLayout matches the timestamps that agreement.ParseRider expects.
const stampLayout = "2006-01-02T15:04Z07:00"

func stamp(t time.Time) string {
	return t.Format(stampLayout)
}

// Agreement reads the signed contract and its riders at the case clock and
// returns the original and current yearly cost. Riders are filtered inside
// agreement.Build, so only riders in force at the clock count.
func Agreement(c *loader.Case) (agreement.Result, error) {
	contract, err := agreement.ParseContract(c.Contract.ID, c.Contract.Text)
	if err != nil {
		return agreement.Result{}, fmt.Errorf("contract %s: %w", c.Contract.ID, err)
	}
	var riders []agreement.Rider
	for _, d := range c.Riders {
		r, err := agreement.ParseRider(d.ID, d.Parent, d.Series, d.Status, stamp(d.At), stamp(d.Effective), d.Text)
		if err != nil {
			return agreement.Result{}, fmt.Errorf("rider %s: %w", d.ID, err)
		}
		riders = append(riders, r)
	}
	return agreement.Build(contract, riders, c.Clock), nil
}

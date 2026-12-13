// Package asof is the time filter. It decides whether a record existed at a clock time.
package asof

import "time"

// layout parses timestamps such as 2026-12-14T16:12+05:30.
const layout = "2006-01-02T15:04Z07:00"

// Parse reads a timestamp that carries its own UTC offset.
func Parse(s string) (time.Time, error) {
    return time.Parse(layout, s)
}

// Visible reports whether a record stamped at existed at the clock time.
// Records stamped exactly at the clock are visible; anything later is not.
func Visible(at, clock time.Time) bool {
    return !at.After(clock)
}
package asof

import (
    "testing"
    "time"
)

func TestVisible(t *testing.T) {
    clock := mustParse(t, "2026-12-14T16:12+05:30")
    cases := []struct {
        name string
        at   string
        want bool
    }{
        {"exactly at the clock", "2026-12-14T16:12+05:30", true},
        {"one minute before", "2026-12-14T16:11+05:30", true},
        {"one minute after", "2026-12-14T16:13+05:30", false},
        {"same instant, UTC offset", "2026-12-14T10:42+00:00", true},
        {"earlier day", "2026-12-13T23:59+05:30", true},
    }
    for _, c := range cases {
        t.Run(c.name, func(t *testing.T) {
            if got := Visible(mustParse(t, c.at), clock); got != c.want {
                t.Fatalf("Visible(%s, clock) = %v, want %v", c.at, got, c.want)
            }
        })
    }
}

func mustParse(t *testing.T, s string) time.Time {
    t.Helper()
    v, err := Parse(s)
    if err != nil {
        t.Fatalf("Parse(%q): %v", s, err)
    }
    return v
}
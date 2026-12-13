package pipeline

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"chief/internal/asof"
	"chief/internal/loader"
)

var bookPattern = regexp.MustCompile(`Write to (\S+) before (\S+) to keep`)

// HoldCheck is one booking mail tested against the rules.
type HoldCheck struct {
	MailID string
	Valid  bool
	Reason string
}

// FollowUpResult says whether a valid booking request reached the desk before the cut-off.
type FollowUpResult struct {
	Desk     string
	Cutoff   time.Time
	Reserved bool
	Checks   []HoldCheck
	Owner    string
	Handoffs []string
}

// FollowUp checks every booking-style mail at or before the clock against the contract's rules:
// right desk, right wording and lot, allowed sender, before the cut-off, and delivered.
func FollowUp(c *loader.Case, mails []loader.Mail, staff []loader.Staff, lot string) (FollowUpResult, error) {
	m := bookPattern.FindStringSubmatch(c.Contract.Text)
	if m == nil {
		return FollowUpResult{}, fmt.Errorf("contract has no booking address")
	}
	cutoff, err := asof.Parse(m[2])
	if err != nil {
		return FollowUpResult{}, fmt.Errorf("cut-off: %w", err)
	}
	org := c.Question.Org
	res := FollowUpResult{Desk: m[1], Cutoff: cutoff, Owner: c.Task.Owner}
	for _, h := range c.Handoffs {
		res.Handoffs = append(res.Handoffs, h.Status)
	}
	for _, ml := range mails {
		if ml.Org != org || ml.At.After(c.Clock) || !isBookingMail(ml.Body) {
			continue
		}
		ok, reason := checkBooking(ml, res.Desk, lot, cutoff, org, staff)
		res.Checks = append(res.Checks, HoldCheck{MailID: ml.ID, Valid: ok, Reason: reason})
		if ok {
			res.Reserved = true
		}
	}
	return res, nil
}

// isBookingMail is true when the first line starts with a HOLD or STATUS keyword.
func isBookingMail(body string) bool {
	first := strings.SplitN(body, "\n", 2)[0]
	return strings.HasPrefix(first, "HOLD ") || strings.HasPrefix(first, "STATUS ")
}

func checkBooking(ml loader.Mail, desk, lot string, cutoff time.Time, org string, staff []loader.Staff) (bool, string) {
	first := strings.Fields(strings.SplitN(ml.Body, "\n", 2)[0])
	if len(first) < 2 || first[0] != "HOLD" {
		return false, "wording is not HOLD " + lot
	}
	if first[1] != lot {
		return false, "wrong lot " + first[1]
	}
	if ml.To != desk {
		return false, "wrong desk " + ml.To
	}
	if !ml.At.Before(cutoff) {
		return false, "sent after the cut-off"
	}
	if !allowedSender(ml.Sender, org, staff) {
		return false, "sender is not an active buyer or procurement lead"
	}
	if ml.Delivery != "delivered" {
		return false, "delivery is " + ml.Delivery
	}
	return true, "valid request delivered to the booking desk"
}

func allowedSender(email, org string, staff []loader.Staff) bool {
	for _, s := range staff {
		if s.Email == email && s.Org == org && s.Active && (s.Role == "buyer" || s.Role == "procurement lead") {
			return true
		}
	}
	return false
}

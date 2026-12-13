package pipeline

import (
	"fmt"

	"chief/internal/approval"
	"chief/internal/loader"
)

// Approval checks the policy limit, the sign-offs and any pause on supplier contact
// for the quote chosen by the price step.
func Approval(c *loader.Case, step PriceStep) (approval.Result, error) {
	if !step.Found {
		return approval.Result{}, fmt.Errorf("no valid quote to check")
	}
	policies := make([]approval.Policy, 0, len(c.Policies))
	for _, p := range c.Policies {
		policies = append(policies, approval.Policy{
			ID:           p.ID,
			At:           p.At,
			VP:           p.VP,
			Finance:      p.Finance,
			MaxBPS:       p.MaxBPS,
			YearOneLimit: p.YearOneLimit,
		})
	}
	pol, ok := approval.LatestPolicy(policies, c.Clock)
	if !ok {
		return approval.Result{}, fmt.Errorf("no policy in force at the clock")
	}
	signoffs := make([]approval.SignOff, 0, len(c.SignOffs))
	for _, s := range c.SignOffs {
		signoffs = append(signoffs, approval.SignOff{
			ID:       s.ID,
			At:       s.At,
			Quote:    s.Quote,
			By:       s.By,
			Decision: s.Decision,
		})
	}
	chats := make([]approval.Chat, 0, len(c.Chats))
	for _, m := range c.Chats {
		chats = append(chats, approval.Chat{
			ID:     m.ID,
			At:     m.At,
			Writer: m.Writer,
			Link:   m.Link,
			Text:   m.Text,
		})
	}
	return approval.Check(pol, step.Quote.ID, c.Task.ID, step.Comparison.BPS, step.Comparison.YearOne, signoffs, chats, c.Clock), nil
}

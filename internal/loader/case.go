package loader

import (
	"fmt"
	"time"
)

// Case is everything one question needs, cut to records at or before the clock.
type Case struct {
	Clock     time.Time
	Question  Question
	Task      Task
	Contract  Document
	Riders    []Document
	Quotes    []Document
	SignOffs  []SignOff
	Policies  []Policy
	Chats     []Chat
	Handoffs  []Handoff
	Reminders []Reminder
	Access    []Access
}

// visible keeps a row of the same org that was dated at or before the clock.
func visible(c Common, org string, clock time.Time) bool {
	return c.Org == org && !c.At.After(clock)
}

// Open builds the case for one question as it stood at the clock.
// The chain is: question -> task -> source agreement -> riders and quotes
// (documents whose parent is the agreement) -> sign-offs on those quotes.
// Chats, handoffs and reminders link to the task. Policy is org-wide.
func Open(s *Store, questions []Question, questionID string, clock time.Time) (*Case, error) {
	c := &Case{Clock: clock}

	found := false
	for _, q := range questions {
		if q.ID == questionID {
			c.Question = q
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("question %s not found", questionID)
	}
	q := c.Question
	if q.At.After(clock) {
		return nil, fmt.Errorf("question %s is dated after the clock", q.ID)
	}
	org := q.Org

	task, ok := findTask(s.Tasks, q.Task, org, clock)
	if !ok {
		return nil, fmt.Errorf("task %s not visible at the clock", q.Task)
	}
	c.Task = task

	contract, ok := findAgreement(s.Documents, task.Source, org, clock)
	if !ok {
		return nil, fmt.Errorf("agreement %s not visible at the clock", task.Source)
	}
	c.Contract = contract

	for _, d := range s.Documents {
		if d.Parent != contract.ID || !visible(d.Common, org, clock) {
			continue
		}
		switch d.Kind {
		case "amendment":
			c.Riders = append(c.Riders, d)
		case "quotation":
			c.Quotes = append(c.Quotes, d)
		}
	}

	quoteIDs := map[string]bool{}
	for _, qt := range c.Quotes {
		quoteIDs[qt.ID] = true
	}
	for _, so := range s.SignOffs {
		if quoteIDs[so.Quote] && visible(so.Common, org, clock) {
			c.SignOffs = append(c.SignOffs, so)
		}
	}
	for _, p := range s.Policies {
		if visible(p.Common, org, clock) {
			c.Policies = append(c.Policies, p)
		}
	}
	for _, m := range s.Chats {
		if m.Link == task.ID && visible(m.Common, org, clock) {
			c.Chats = append(c.Chats, m)
		}
	}
	for _, h := range s.Handoffs {
		if h.Task == task.ID && visible(h.Common, org, clock) {
			c.Handoffs = append(c.Handoffs, h)
		}
	}
	for _, r := range s.Reminders {
		if r.Task == task.ID && visible(r.Common, org, clock) {
			c.Reminders = append(c.Reminders, r)
		}
	}
	for _, a := range s.Access {
		if a.Viewer == q.Viewer && visible(a.Common, org, clock) {
			c.Access = append(c.Access, a)
		}
	}
	return c, nil
}

func findTask(tasks []Task, id, org string, clock time.Time) (Task, bool) {
	for _, t := range tasks {
		if t.ID == id && visible(t.Common, org, clock) {
			return t, true
		}
	}
	return Task{}, false
}

func findAgreement(docs []Document, id, org string, clock time.Time) (Document, bool) {
	for _, d := range docs {
		if d.ID == id && d.Kind == "agreement" && visible(d.Common, org, clock) {
			return d, true
		}
	}
	return Document{}, false
}

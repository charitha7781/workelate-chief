// Package solve answers one question at one clock time in the GUIDE.md output shape.
package solve

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"chief/internal/loader"
)

var (
	ist        = time.FixedZone("IST", 19800)
	lotRe      = regexp.MustCompile(`Schedule (\S+?)\.`)
	supplierRe = regexp.MustCompile(`Only offers from (\S+) count\.`)
	bookRe     = regexp.MustCompile(`Write to (\S+) before (\S+) to keep`)
)

func stamp(t time.Time) string { return t.In(ist).Format("2006-01-02T15:04-07:00") }

// Row is one output line. A nil group is written as null.
type Row struct {
	Q         string     `json:"q"`
	Agreement *Agreement `json:"agreement"`
	Price     *Price     `json:"price"`
	Approval  *Approval  `json:"approval"`
	Followup  *Followup  `json:"followup"`
	Next      *Next      `json:"next"`
}

type Agreement struct {
	Source   string   `json:"source"`
	Riders   []string `json:"riders"`
	Lot      string   `json:"lot"`
	Desk     string   `json:"desk"`
	Cutoff   string   `json:"cutoff"`
	Original int64    `json:"original"`
	Current  int64    `json:"current"`
}

type Price struct {
	Quote    string `json:"quote"`
	Letter   string `json:"letter"`
	Annual   int64  `json:"annual"`
	Increase int64  `json:"increase"`
	BPS      int64  `json:"bps"`
	YearOne  int64  `json:"year_one"`
}

type Approval struct {
	Instruction *string `json:"instruction"`
	Paused      bool    `json:"paused"`
	Policy      string  `json:"policy"`
	VP          *string `json:"vp"`
	Finance     *string `json:"finance"`
	OverLimit   bool    `json:"over_limit"`
	Cleared     bool    `json:"cleared"`
}

type Followup struct {
	Owner   string  `json:"owner"`
	Handoff *string `json:"handoff"`
	Due     string  `json:"due"`
	State   string  `json:"state"`
	Receipt *string `json:"receipt"`
}

type Next struct {
	Action   string  `json:"action"`
	Reminder string  `json:"reminder"`
	Ring     *string `json:"ring"`
	Ledger   *string `json:"ledger"`
}

// Engine holds the tables and a staff index.
type Engine struct {
	s       *loader.Store
	byEmail map[string]loader.Staff // key: org + email
	Ledger  map[string]bool         // reminder keys already proposed; nil turns the guard off
}

func New(s *loader.Store, staff []loader.Staff) *Engine {
	e := &Engine{s: s, byEmail: map[string]loader.Staff{}}
	for _, p := range staff {
		e.byEmail[p.Org+"|"+p.Email] = p
	}
	return e
}

// latest returns the most recently recorded row that passes ok.
func latest[T any](rows []T, at func(T) time.Time, ok func(T) bool) (best T, found bool) {
	for _, r := range rows {
		if ok(r) && (!found || at(r).After(at(best))) {
			best, found = r, true
		}
	}
	return
}

// lines sums the "name | INR amount | term" lines of that name. Monthly amounts become yearly.
func lines(text, name string) (total int64) {
	for _, l := range strings.Split(text, "\n") {
		p := strings.Split(l, "|")
		if len(p) != 3 || strings.TrimSpace(p[0]) != name {
			continue
		}
		n, err := strconv.ParseInt(strings.ReplaceAll(strings.TrimPrefix(strings.TrimSpace(p[1]), "INR "), ",", ""), 10, 64)
		if err != nil {
			continue
		}
		if strings.TrimSpace(p[2]) == "month" {
			n *= 12
		}
		total += n
	}
	return
}

// divRound rounds halves away from zero; den is positive.
func divRound(num, den int64) int64 {
	if num < 0 {
		return -divRound(-num, den)
	}
	return (2*num + den) / (2 * den)
}

// Answer reads only records of the question's org and the task's room, up to the clock.
func (e *Engine) Answer(q loader.Question, clock time.Time) Row {
	row := Row{Q: q.ID}
	s := e.s
	task, ok := latest(s.Tasks, func(t loader.Task) time.Time { return t.At }, func(t loader.Task) bool {
		return t.ID == q.Task && t.Org == q.Org && !t.At.After(clock)
	})
	if !ok {
		return row
	}
	see := func(c loader.Common) bool { return c.Org == q.Org && c.Room == task.Room && !c.At.After(clock) }

	granted := func(viewer string, when time.Time) bool {
		a, ok := latest(s.Access, func(a loader.Access) time.Time { return a.At }, func(a loader.Access) bool {
			return see(a.Common) && a.Viewer == viewer && !a.At.After(when)
		})
		return ok && a.State == "grant"
	}
	if !granted(q.Viewer, clock) {
		return row
	}

	// 1. Agreement
	doc, ok := latest(s.Documents, func(d loader.Document) time.Time { return d.At }, func(d loader.Document) bool {
		return see(d.Common) && d.ID == task.Source && d.Status == "signed"
	})
	if !ok {
		return row
	}
	lot, sup, book := lotRe.FindStringSubmatch(doc.Text), supplierRe.FindStringSubmatch(doc.Text), bookRe.FindStringSubmatch(doc.Text)
	if lot == nil || sup == nil || book == nil {
		return row
	}
	cutoff, err := time.Parse("2006-01-02T15:04Z07:00", book[2])
	if err != nil {
		return row
	}
	riders := map[string]loader.Document{}
	for _, d := range s.Documents {
		if see(d.Common) && d.Parent == doc.ID && d.Kind == "amendment" && d.Status == "signed" && !d.Effective.After(clock) {
			if cur, ok := riders[d.Series]; !ok || d.At.After(cur.At) {
				riders[d.Series] = d
			}
		}
	}
	ag := &Agreement{Source: doc.ID, Riders: []string{}, Lot: lot[1], Desk: book[1], Cutoff: stamp(cutoff), Original: lines(doc.Text, "Fleet")}
	ag.Current = ag.Original
	for _, r := range riders {
		ag.Riders = append(ag.Riders, r.ID)
		ag.Current += lines(r.Text, "Standby vehicles") - lines(r.Text, "Service credit")
	}
	row.Agreement = ag

	// 2. Price: highest revision that the supplier actually mailed to us.
	var quote loader.Document
	var letter string
	for _, d := range s.Documents {
		if !see(d.Common) || d.Kind != "quotation" || d.Parent != doc.ID || d.Lot != ag.Lot || d.Status != "issued" ||
			d.Effective.After(clock) || (d.AccessEnds != nil && !clock.Before(*d.AccessEnds)) {
			continue
		}
		m, ok := latest(s.Mail, func(m loader.Mail) time.Time { return m.At }, func(m loader.Mail) bool {
			if !see(m.Common) || m.Sender != sup[1] || m.Delivery != "received" {
				return false
			}
			for _, f := range m.Files {
				if f == d.ID {
					return true
				}
			}
			return false
		})
		if ok && (letter == "" || d.Revision > quote.Revision || (d.Revision == quote.Revision && d.At.After(quote.At))) {
			quote, letter = d, m.ID
		}
	}
	if letter != "" && ag.Current > 0 {
		annual := lines(quote.Text, "Fleet") + lines(quote.Text, "Dispatch")
		inc := annual - ag.Current
		row.Price = &Price{quote.ID, letter, annual, inc, divRound(10000*inc, ag.Current), annual + lines(quote.Text, "Mobilisation")}
	}

	// 3. Approval
	pol, hasPol := latest(s.Policies, func(p loader.Policy) time.Time { return p.At }, func(p loader.Policy) bool { return see(p.Common) })
	paused, cleared := false, false
	if hasPol {
		ap := &Approval{Policy: pol.ID}
		if p := row.Price; p != nil {
			// Compare the exact rate, not the rounded basis points.
			ap.OverLimit = 10000*p.Increase > pol.MaxBPS*ag.Current || p.YearOne > pol.YearOneLimit
			sign := func(by string) (loader.SignOff, bool) {
				return latest(s.SignOffs, func(x loader.SignOff) time.Time { return x.At }, func(x loader.SignOff) bool {
					return see(x.Common) && x.Quote == p.Quote && x.By == by
				})
			}
			vp, hasVP := sign(pol.VP)
			fin, hasFin := sign(pol.Finance)
			if hasVP {
				ap.VP = &vp.ID
			}
			if hasFin {
				ap.Finance = &fin.ID
			}
			vpOK := hasVP && (vp.Decision == "exception" || (!ap.OverLimit && vp.Decision == "approved"))
			ap.Cleared = vpOK && hasFin && fin.Decision == "cleared"
		}
		// The instruction is the VP's latest chat on this task, pause or not.
		if c, ok := latest(s.Chats, func(c loader.Chat) time.Time { return c.At }, func(c loader.Chat) bool {
			return see(c.Common) && c.Writer == pol.VP && c.Link == task.ID
		}); ok {
			ap.Instruction = &c.ID
			ap.Paused = strings.HasPrefix(c.Text, "Pause supplier contact")
		}
		paused, cleared, row.Approval = ap.Paused, ap.Cleared, ap
	}

	// 4. Follow-up
	accepted := func(when time.Time) (loader.Handoff, bool) {
		return latest(s.Handoffs, func(h loader.Handoff) time.Time { return h.At }, func(h loader.Handoff) bool {
			return see(h.Common) && h.Task == task.ID && h.Status == "accepted" && !h.At.After(when)
		})
	}
	ownerAt := func(when time.Time) string {
		if h, ok := accepted(when); ok {
			return h.To
		}
		return task.Owner
	}
	var receipt loader.Mail
	got := false
	for _, m := range s.Mail {
		if !see(m.Common) || m.Delivery != "delivered" || m.To != ag.Desk || m.At.Before(task.At) || !m.At.Before(cutoff) ||
			!strings.HasPrefix(m.Body, "HOLD "+ag.Lot+" / ") {
			continue
		}
		p, known := e.byEmail[q.Org+"|"+m.Sender]
		if !known || (p.ID != ownerAt(m.At) && !(p.Role == "lead" && granted(p.ID, m.At))) {
			continue
		}
		if !got || m.At.Before(receipt.At) {
			receipt, got = m, true
		}
	}
	owner := ownerAt(clock)
	fu := &Followup{Owner: owner, Due: stamp(task.Due)}
	if h, ok := accepted(clock); ok {
		fu.Handoff = &h.ID
	}
	switch {
	case got:
		fu.Receipt = &receipt.ID
		fu.State = "kept"
		if receipt.At.After(task.Due) {
			fu.State = "late"
		}
	case !clock.Before(cutoff):
		fu.State = "expired"
	case clock.After(task.Due):
		fu.State = "overdue"
	default:
		fu.State = "open"
	}
	row.Followup = fu

	// 5. Next action and reminder
	nx := &Next{Action: "request_hold", Reminder: "none"}
	switch {
	case got:
		nx.Action = "closed"
	case !clock.Before(cutoff):
		nx.Action = "escalate"
	case paused:
		nx.Action = "pause_contact"
	case cleared:
		nx.Action = "review_price"
	}
	rem, has := latest(s.Reminders, func(r loader.Reminder) time.Time { return r.At }, func(r loader.Reminder) bool {
		return see(r.Common) && r.Task == task.ID
	})
	if has {
		nx.Ledger = &rem.ID
	}
	live := has && rem.Status == "open"
	if got || !clock.Before(cutoff) {
		if live {
			nx.Reminder = "cancel"
		}
	} else {
		ring := task.Due.Add(-15 * time.Minute)
		text := stamp(ring)
		nx.Ring = &text
		switch {
		case !live:
			nx.Reminder = "create"
		case rem.Owner == owner && rem.Due.Equal(ring):
			nx.Reminder = "keep"
		default:
			nx.Reminder = "replace"
		}
		// Replay guard: a reminder already proposed for this owner and time is kept, not repeated.
		key := task.ID + "|" + owner + "|" + text
		if e.Ledger != nil && nx.Reminder != "keep" {
			if e.Ledger[key] {
				nx.Reminder = "keep"
			} else {
				e.Ledger[key] = true
			}
		}
	}
	row.Next = nx
	return row
}
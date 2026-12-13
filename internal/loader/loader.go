// Package loader reads the JSON Lines tables of one data folder into typed records.
// Times keep their offsets, and every record keeps its org and room.
package loader

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"chief/internal/asof"
)

// Common is carried by every record.
type Common struct {
	ID   string
	Org  string
	Room string
	At   time.Time
}

// Document is a contract, a rider or a quotation.
type Document struct {
	Common
	Kind       string
	Title      string
	Parent     string
	Status     string
	Effective  time.Time
	Text       string
	Revision   int
	Lot        string
	AccessEnds *time.Time
	Series     string
}

type Task struct {
	Common
	Source  string
	Origin  string
	Owner   string
	Due     time.Time
	Title   string
	Summary string
}

type Policy struct {
	Common
	VP           string
	Finance      string
	MaxBPS       int64
	YearOneLimit int64
	Note         string
}

type SignOff struct {
	Common
	Quote    string
	By       string
	Decision string
}

type Chat struct {
	Common
	Writer string
	Text   string
	Link   string
}

type Mail struct {
	Common
	Thread   string
	Sender   string
	To       string
	Subject  string
	Body     string
	Delivery string
	Files    []string
}

type Handoff struct {
	Common
	Task   string
	To     string
	Status string
}

type Reminder struct {
	Common
	Task   string
	Owner  string
	Due    time.Time
	Status string
}

type Access struct {
	Common
	Viewer string
	State  string
}

// Store holds every table of one data folder.
type Store struct {
	Documents []Document
	Tasks     []Task
	Policies  []Policy
	SignOffs  []SignOff
	Chats     []Chat
	Mail      []Mail
	Handoffs  []Handoff
	Reminders []Reminder
	Access    []Access
}

// header is the part every raw row shares.
type header struct {
	ID   string `json:"id"`
	Org  string `json:"org"`
	Room string `json:"room"`
	At   string `json:"at"`
}

type rawDocument struct {
	header
	Kind       string  `json:"kind"`
	Title      string  `json:"title"`
	Parent     *string `json:"parent"`
	Status     string  `json:"status"`
	Effective  string  `json:"effective"`
	Text       string  `json:"text"`
	Revision   int     `json:"revision"`
	Lot        *string `json:"lot"`
	AccessEnds *string `json:"access_ends"`
	Series     *string `json:"series"`
}

type rawTask struct {
	header
	Source  string `json:"source"`
	Origin  string `json:"origin"`
	Owner   string `json:"owner"`
	Due     string `json:"due"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
}

type rawPolicy struct {
	header
	VP           string `json:"vp"`
	Finance      string `json:"finance"`
	MaxBPS       int64  `json:"max_bps"`
	YearOneLimit int64  `json:"year_one_limit"`
	Note         string `json:"note"`
}

type rawSignOff struct {
	header
	Quote    string `json:"quote"`
	By       string `json:"by"`
	Decision string `json:"decision"`
}

type rawChat struct {
	header
	Writer string `json:"writer"`
	Text   string `json:"text"`
	Link   string `json:"link"`
}

type rawMail struct {
	header
	Thread   string   `json:"thread"`
	Sender   string   `json:"sender"`
	To       string   `json:"to"`
	Subject  string   `json:"subject"`
	Body     string   `json:"body"`
	Delivery string   `json:"delivery"`
	Files    []string `json:"files"`
}

type rawHandoff struct {
	header
	Task   string `json:"task"`
	To     string `json:"to"`
	Status string `json:"status"`
}

type rawReminder struct {
	header
	Task   string `json:"task"`
	Owner  string `json:"owner"`
	Due    string `json:"due"`
	Status string `json:"status"`
}

type rawAccess struct {
	header
	Viewer string `json:"viewer"`
	State  string `json:"state"`
}

// Load reads every table in dir. A missing or malformed table is an error.
func Load(dir string) (*Store, error) {
	var err error
	s := &Store{}
	if s.Documents, err = readAs(dir, "documents", documentOf); err != nil {
		return nil, err
	}
	if s.Tasks, err = readAs(dir, "tasks", taskOf); err != nil {
		return nil, err
	}
	if s.Policies, err = readAs(dir, "policy", policyOf); err != nil {
		return nil, err
	}
	if s.SignOffs, err = readAs(dir, "signoffs", signOffOf); err != nil {
		return nil, err
	}
	if s.Chats, err = readAs(dir, "chat", chatOf); err != nil {
		return nil, err
	}
	if s.Mail, err = readAs(dir, "mail", mailOf); err != nil {
		return nil, err
	}
	if s.Handoffs, err = readAs(dir, "handoffs", handoffOf); err != nil {
		return nil, err
	}
	if s.Reminders, err = readAs(dir, "reminders", reminderOf); err != nil {
		return nil, err
	}
	if s.Access, err = readAs(dir, "access", accessOf); err != nil {
		return nil, err
	}
	return s, nil
}

// readAs reads one table and converts each raw row.
func readAs[T, R any](dir, table string, convert func(T) (R, error)) ([]R, error) {
	raw, err := readRows[T](filepath.Join(dir, table+".jsonl"))
	if err != nil {
		return nil, err
	}
	out := make([]R, 0, len(raw))
	for i, r := range raw {
		v, err := convert(r)
		if err != nil {
			return nil, fmt.Errorf("%s row %d: %w", table, i+1, err)
		}
		out = append(out, v)
	}
	return out, nil
}

// readRows decodes each non-empty line of a JSON Lines file.
func readRows[T any](path string) ([]T, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	var out []T
	for n := 1; ; n++ {
		line, err := r.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var row T
			if uerr := json.Unmarshal(line, &row); uerr != nil {
				return nil, fmt.Errorf("%s line %d: %w", path, n, uerr)
			}
			out = append(out, row)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func common(h header) (Common, error) {
	at, err := asof.Parse(h.At)
	if err != nil {
		return Common{}, fmt.Errorf("at: %w", err)
	}
	return Common{ID: h.ID, Org: h.Org, Room: h.Room, At: at}, nil
}

func optionalTime(s *string) (*time.Time, error) {
	if s == nil {
		return nil, nil
	}
	t, err := asof.Parse(*s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func optionalString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func documentOf(r rawDocument) (Document, error) {
	c, err := common(r.header)
	if err != nil {
		return Document{}, err
	}
	effective, err := asof.Parse(r.Effective)
	if err != nil {
		return Document{}, fmt.Errorf("effective: %w", err)
	}
	ends, err := optionalTime(r.AccessEnds)
	if err != nil {
		return Document{}, fmt.Errorf("access_ends: %w", err)
	}
	return Document{
		Common:     c,
		Kind:       r.Kind,
		Title:      r.Title,
		Parent:     optionalString(r.Parent),
		Status:     r.Status,
		Effective:  effective,
		Text:       r.Text,
		Revision:   r.Revision,
		Lot:        optionalString(r.Lot),
		AccessEnds: ends,
		Series:     optionalString(r.Series),
	}, nil
}

func taskOf(r rawTask) (Task, error) {
	c, err := common(r.header)
	if err != nil {
		return Task{}, err
	}
	due, err := asof.Parse(r.Due)
	if err != nil {
		return Task{}, fmt.Errorf("due: %w", err)
	}
	return Task{Common: c, Source: r.Source, Origin: r.Origin, Owner: r.Owner, Due: due, Title: r.Title, Summary: r.Summary}, nil
}

func policyOf(r rawPolicy) (Policy, error) {
	c, err := common(r.header)
	if err != nil {
		return Policy{}, err
	}
	return Policy{Common: c, VP: r.VP, Finance: r.Finance, MaxBPS: r.MaxBPS, YearOneLimit: r.YearOneLimit, Note: r.Note}, nil
}

func signOffOf(r rawSignOff) (SignOff, error) {
	c, err := common(r.header)
	if err != nil {
		return SignOff{}, err
	}
	return SignOff{Common: c, Quote: r.Quote, By: r.By, Decision: r.Decision}, nil
}

func chatOf(r rawChat) (Chat, error) {
	c, err := common(r.header)
	if err != nil {
		return Chat{}, err
	}
	return Chat{Common: c, Writer: r.Writer, Text: r.Text, Link: r.Link}, nil
}

func mailOf(r rawMail) (Mail, error) {
	c, err := common(r.header)
	if err != nil {
		return Mail{}, err
	}
	return Mail{Common: c, Thread: r.Thread, Sender: r.Sender, To: r.To, Subject: r.Subject, Body: r.Body, Delivery: r.Delivery, Files: r.Files}, nil
}

func handoffOf(r rawHandoff) (Handoff, error) {
	c, err := common(r.header)
	if err != nil {
		return Handoff{}, err
	}
	return Handoff{Common: c, Task: r.Task, To: r.To, Status: r.Status}, nil
}

func reminderOf(r rawReminder) (Reminder, error) {
	c, err := common(r.header)
	if err != nil {
		return Reminder{}, err
	}
	due, err := asof.Parse(r.Due)
	if err != nil {
		return Reminder{}, fmt.Errorf("due: %w", err)
	}
	return Reminder{Common: c, Task: r.Task, Owner: r.Owner, Due: due, Status: r.Status}, nil
}

func accessOf(r rawAccess) (Access, error) {
	c, err := common(r.header)
	if err != nil {
		return Access{}, err
	}
	return Access{Common: c, Viewer: r.Viewer, State: r.State}, nil
}

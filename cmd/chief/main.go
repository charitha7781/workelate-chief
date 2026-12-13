// Command chief answers every question in a data folder, optionally at a chosen clock time.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"chief/internal/loader"
	"chief/internal/solve"
)

// loadLedger reads reminder keys from an earlier run. No path means no ledger.
func loadLedger(path string) (map[string]bool, error) {
	if path == "" {
		return nil, nil
	}
	led := map[string]bool{}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return led, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &led); err != nil {
		return nil, fmt.Errorf("ledger %s: %w", path, err)
	}
	return led, nil
}

func saveLedger(path string, led map[string]bool) error {
	if path == "" {
		return nil
	}
	b, err := json.MarshalIndent(led, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func run(dir, out string, clock *time.Time, ledgerPath string) error {
	start := time.Now()
	store, err := loader.Load(dir)
	if err != nil {
		return err
	}
	staff, err := loader.LoadStaff(dir)
	if err != nil {
		return err
	}
	questions, err := loader.LoadQuestions(dir)
	if err != nil {
		return err
	}
	led, err := loadLedger(ledgerPath)
	if err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	engine := solve.New(store, staff)
	engine.Ledger = led
	enc := json.NewEncoder(w)
	for _, q := range questions {
		at := q.At
		if clock != nil {
			at = *clock
		}
		if err := enc.Encode(engine.Answer(q, at)); err != nil {
			return err
		}
	}
	if err := saveLedger(ledgerPath, led); err != nil {
		return err
	}
	fmt.Printf("%d answers written to %s in %v\n", len(questions), out, time.Since(start))
	return w.Flush()
}

func main() {
	usage := "usage: chief answer <data folder> <output.jsonl> [--at 16:24] [--ledger ledger.json]"
	var atValue, ledgerValue string
	var pos []string
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--at" && i+1 < len(args):
			atValue = args[i+1]
			i++
		case args[i] == "--ledger" && i+1 < len(args):
			ledgerValue = args[i+1]
			i++
		default:
			pos = append(pos, args[i])
		}
	}
	if len(pos) != 3 || pos[0] != "answer" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var clock *time.Time
	if atValue != "" {
		t, err := time.Parse("2006-01-02T15:04Z07:00", "2026-12-14T"+atValue+"+05:30")
		if err != nil {
			fmt.Fprintln(os.Stderr, "bad --at value:", err)
			os.Exit(2)
		}
		clock = &t
	}
	if err := run(pos[1], pos[2], clock, ledgerValue); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
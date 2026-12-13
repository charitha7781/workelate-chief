// Command chief answers every question in a data folder.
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

func run(dir, out string) error {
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
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	engine := solve.New(store, staff)
	enc := json.NewEncoder(w)
	for _, q := range questions {
		if err := enc.Encode(engine.Answer(q, q.At)); err != nil {
			return err
		}
	}
	fmt.Printf("%d answers written to %s in %v\n", len(questions), out, time.Since(start))
	return w.Flush()
}

func main() {
	if len(os.Args) != 4 || os.Args[1] != "answer" {
		fmt.Fprintln(os.Stderr, "usage: chief answer <data folder> <output.jsonl>")
		os.Exit(2)
	}
	if err := run(os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

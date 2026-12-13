package main

import (
    "bufio"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"
)

// The ten tables the pilot reads, plus the question file.
var tables = []string{"access", "chat", "documents", "handoffs", "mail", "policy", "reminders", "signoffs", "staff", "tasks"}

// readJSONL returns each non-empty line of a .jsonl file as a decoded object.
func readJSONL(path string) ([]map[string]any, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()
    r := bufio.NewReader(f)
    var rows []map[string]any
    for n := 1; ; n++ {
        line, err := r.ReadBytes('\n')
        if len(strings.TrimSpace(string(line))) > 0 {
            var row map[string]any
            if uerr := json.Unmarshal(line, &row); uerr != nil {
                return nil, fmt.Errorf("%s line %d: %w", path, n, uerr)
            }
            rows = append(rows, row)
        }
        if err == io.EOF {
            break
        }
        if err != nil {
            return nil, err
        }
    }
    return rows, nil
}

func main() {
    if len(os.Args) != 3 || os.Args[1] != "inspect" {
        fmt.Fprintln(os.Stderr, "usage: chief inspect <folder>")
        os.Exit(2)
    }
    dir := os.Args[2]
    for _, name := range append([]string{"questions"}, tables...) {
        rows, err := readJSONL(filepath.Join(dir, name+".jsonl"))
        if err != nil {
            fmt.Fprintln(os.Stderr, err)
            os.Exit(1)
        }
        fmt.Printf("%-10s %d\n", name, len(rows))
    }
}
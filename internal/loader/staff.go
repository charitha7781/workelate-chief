package loader

import "path/filepath"

// Staff is one person. Match people by ID or email, never by name.
type Staff struct {
	ID     string
	Org    string
	Name   string
	Email  string
	Role   string
	Active bool
}

type rawStaff struct {
	ID     string `json:"id"`
	Org    string `json:"org"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Active bool   `json:"active"`
}

// LoadStaff reads staff.jsonl from dir.
func LoadStaff(dir string) ([]Staff, error) {
	raw, err := readRows[rawStaff](filepath.Join(dir, "staff.jsonl"))
	if err != nil {
		return nil, err
	}
	out := make([]Staff, 0, len(raw))
	for _, r := range raw {
		out = append(out, Staff{ID: r.ID, Org: r.Org, Name: r.Name, Email: r.Email, Role: r.Role, Active: r.Active})
	}
	return out, nil
}

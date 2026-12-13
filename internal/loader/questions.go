package loader

// Question is a buyer's question, asked at a clock time about one task.
type Question struct {
	Common
	Viewer string
	Task   string
	Text   string
}

type rawQuestion struct {
	header
	Viewer string `json:"viewer"`
	Task   string `json:"task"`
	Text   string `json:"text"`
}

// LoadQuestions reads questions.jsonl from dir.
func LoadQuestions(dir string) ([]Question, error) {
	return readAs(dir, "questions", questionOf)
}

func questionOf(r rawQuestion) (Question, error) {
	c, err := common(r.header)
	if err != nil {
		return Question{}, err
	}
	return Question{Common: c, Viewer: r.Viewer, Task: r.Task, Text: r.Text}, nil
}

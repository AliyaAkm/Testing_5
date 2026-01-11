package report

import (
	"html/template"
	"os"
	"path/filepath"
	"time"
)

type Status string

const (
	Pass Status = "PASS"
	Fail Status = "FAIL"
	Info Status = "INFO"
)

type Step struct {
	Time       string
	Status     Status
	Message    string
	Screenshot string
}

type TestCase struct {
	Name  string
	Steps []Step
}

type Report struct {
	StartedAt string
	EndedAt   string
	Tests     []TestCase
	dir       string
}

func New(dir string) *Report {
	return &Report{
		StartedAt: time.Now().Format(time.RFC3339),
		dir:       dir,
	}
}

func (r *Report) AddTest(name string) int {
	r.Tests = append(r.Tests, TestCase{Name: name})
	return len(r.Tests) - 1
}

func (r *Report) AddStep(testIndex int, st Status, msg, screenshot string) {
	r.Tests[testIndex].Steps = append(r.Tests[testIndex].Steps, Step{
		Time:       time.Now().Format("15:04:05"),
		Status:     st,
		Message:    msg,
		Screenshot: screenshot,
	})
}

func (r *Report) Flush() (string, error) {
	r.EndedAt = time.Now().Format(time.RFC3339)
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return "", err
	}

	out := filepath.Join(r.dir, "extent_like_report.html")
	f, err := os.Create(out)
	if err != nil {
		return "", err
	}
	defer f.Close()

	tpl := template.Must(template.New("r").Parse(htmlTemplate))
	if err := tpl.Execute(f, r); err != nil {
		return "", err
	}
	return out, nil
}

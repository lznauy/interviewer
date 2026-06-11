package detect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/lznauy/interviewer/internal/bank"
)

func writeBank(t *testing.T, dir string, b bank.Bank) {
	t.Helper()
	data, _ := json.MarshalIndent(b, "", "  ")
	os.WriteFile(filepath.Join(dir, "bank.json"), data, 0644)
}

func TestRun_Empty(t *testing.T) {
	dir := t.TempDir()
	sessions, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(sessions) != 0 {
		t.Errorf("len = %d, want 0", len(sessions))
	}
}

func TestRun_SingleSession(t *testing.T) {
	dir := t.TempDir()
	writeBank(t, dir, bank.Bank{
		ID:        "test-2026",
		ResumeRef: "resume.json",
		Questions: []bank.Question{
			{ID: 1, Topic: "go", Result: bank.Correct},
			{ID: 2, Topic: "go", Result: bank.Wrong},
		},
	})
	sessions, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("len = %d, want 1", len(sessions))
	}
	s := sessions[0]
	if s.ID != "test-2026" {
		t.Errorf("ID = %q, want %q", s.ID, "test-2026")
	}
	if s.Questions != 2 {
		t.Errorf("Questions = %d, want 2", s.Questions)
	}
	if s.CorrectRate != 0.5 {
		t.Errorf("CorrectRate = %f, want 0.5", s.CorrectRate)
	}
}

func TestRun_NestedSessions(t *testing.T) {
	root := t.TempDir()
	// Create session at root
	writeBank(t, root, bank.Bank{ID: "root", Questions: []bank.Question{{ID: 1, Result: bank.Correct}}})
	// Create session at subdirectory
	sub := filepath.Join(root, "sub")
	os.Mkdir(sub, 0755)
	writeBank(t, sub, bank.Bank{ID: "sub", Questions: []bank.Question{{ID: 1, Result: bank.Wrong}}})

	sessions, err := Run(root)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(sessions) != 2 {
		t.Errorf("len = %d, want 2", len(sessions))
	}
}

func TestRun_SortedByDir(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a")
	b := filepath.Join(root, "b")
	os.Mkdir(a, 0755)
	os.Mkdir(b, 0755)
	writeBank(t, a, bank.Bank{ID: "a", Questions: []bank.Question{{ID: 1, Result: bank.Correct}}})
	writeBank(t, b, bank.Bank{ID: "b", Questions: []bank.Question{{ID: 1, Result: bank.Wrong}}})

	sessions, err := Run(root)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("len = %d, want 2", len(sessions))
	}
	if sessions[0].Dir > sessions[1].Dir {
		t.Error("sessions not sorted by dir")
	}
}

func TestRunAndFormat(t *testing.T) {
	dir := t.TempDir()
	writeBank(t, dir, bank.Bank{ID: "test", Questions: []bank.Question{{ID: 1, Result: bank.Correct}}})
	data, err := RunAndFormat(dir)
	if err != nil {
		t.Fatalf("RunAndFormat: %v", err)
	}
	var output Output
	if err := json.Unmarshal(data, &output); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(output.Sessions) != 1 {
		t.Errorf("len = %d, want 1", len(output.Sessions))
	}
}

func TestRunAndFormat_Empty(t *testing.T) {
	dir := t.TempDir()
	data, err := RunAndFormat(dir)
	if err != nil {
		t.Fatalf("RunAndFormat: %v", err)
	}
	var output Output
	json.Unmarshal(data, &output)
	if output.Sessions == nil {
		t.Error("expected empty array, not nil")
	}
}

package resume

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeResume(t *testing.T, dir string, r Resume) {
	t.Helper()
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "resume.json"), data, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	writeResume(t, dir, Resume{
		Name:       "张三",
		TotalYears: 5,
		IsCS:       true,
		Skills:     []string{"Go", "Redis"},
		Projects: []Project{
			{Name: "IM系统", Depth: 3, TechStack: []string{"Go", "gRPC"}},
		},
	})
	r, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if r.Name != "张三" {
		t.Errorf("Name = %q, want %q", r.Name, "张三")
	}
	if r.TotalYears != 5 {
		t.Errorf("TotalYears = %d, want 5", r.TotalYears)
	}
}

func TestLoad_NotFound(t *testing.T) {
	dir := t.TempDir()
	_, err := Load(dir)
	if err == nil {
		t.Error("expected error for missing resume.json")
	}
}

func TestVocabulary(t *testing.T) {
	r := &Resume{
		Skills: []string{"Go", "Redis"},
		Projects: []Project{
			{Name: "p1", TechStack: []string{"Go", "gRPC"}},
			{Name: "p2", TechStack: []string{"MySQL"}},
		},
	}
	vocab := r.Vocabulary()
	expected := []string{"Go", "Redis", "gRPC", "MySQL"}
	for _, tag := range expected {
		if !vocab[tag] {
			t.Errorf("Vocabulary() missing %q", tag)
		}
	}
	if len(vocab) != 4 {
		t.Errorf("len(Vocabulary()) = %d, want 4", len(vocab))
	}
}

func TestVocabulary_Dedup(t *testing.T) {
	r := &Resume{
		Skills: []string{"Go"},
		Projects: []Project{
			{Name: "p1", TechStack: []string{"Go"}},
		},
	}
	vocab := r.Vocabulary()
	if len(vocab) != 1 {
		t.Errorf("len(Vocabulary()) = %d, want 1 (Go deduped)", len(vocab))
	}
}

package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/lznauy/interviewer/internal/resume"
)

func writeResume(t *testing.T, dir string, r resume.Resume) {
	t.Helper()
	data, _ := json.MarshalIndent(r, "", "  ")
	os.WriteFile(filepath.Join(dir, "resume.json"), data, 0644)
}

func TestResume_Valid(t *testing.T) {
	dir := t.TempDir()
	writeResume(t, dir, resume.Resume{
		Name:       "张三",
		TotalYears: 5,
		Skills:     []string{"Go"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 2, TechStack: []string{"Go"}},
		},
	})
	result := Resume(dir)
	if !result.Valid {
		t.Errorf("expected valid, got errors: %v", result.Errors)
	}
}

func TestResume_MissingName(t *testing.T) {
	dir := t.TempDir()
	writeResume(t, dir, resume.Resume{
		Skills: []string{"Go"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 2, TechStack: []string{"Go"}},
		},
	})
	result := Resume(dir)
	if result.Valid {
		t.Error("expected invalid for missing name")
	}
}

func TestResume_EmptySkills(t *testing.T) {
	dir := t.TempDir()
	writeResume(t, dir, resume.Resume{
		Name: "张三",
		Projects: []resume.Project{
			{Name: "p1", Depth: 2, TechStack: []string{"Go"}},
		},
	})
	result := Resume(dir)
	if result.Valid {
		t.Error("expected invalid for empty skills")
	}
}

func TestResume_InvalidDepth(t *testing.T) {
	dir := t.TempDir()
	writeResume(t, dir, resume.Resume{
		Name:   "张三",
		Skills: []string{"Go"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 4, TechStack: []string{"Go"}},
		},
	})
	result := Resume(dir)
	if result.Valid {
		t.Error("expected invalid for depth=4")
	}
}

func TestResume_NegativeYears(t *testing.T) {
	dir := t.TempDir()
	writeResume(t, dir, resume.Resume{
		Name:       "张三",
		TotalYears: -1,
		Skills:     []string{"Go"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 2, TechStack: []string{"Go"}},
		},
	})
	result := Resume(dir)
	if result.Valid {
		t.Error("expected invalid for negative years")
	}
}

func TestResume_MissingFile(t *testing.T) {
	dir := t.TempDir()
	result := Resume(dir)
	if result.Valid {
		t.Error("expected invalid for missing file")
	}
}

func TestResume_MultipleErrors(t *testing.T) {
	dir := t.TempDir()
	writeResume(t, dir, resume.Resume{
		TotalYears: -1,
		Projects: []resume.Project{
			{Name: "", Depth: 0, TechStack: nil},
		},
	})
	result := Resume(dir)
	if result.Valid {
		t.Error("expected invalid")
	}
	if len(result.Errors) < 3 {
		t.Errorf("expected >= 3 errors, got %d: %v", len(result.Errors), result.Errors)
	}
}

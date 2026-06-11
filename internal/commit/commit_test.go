package commit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/lznauy/interviewer/internal/bank"
	"github.com/lznauy/interviewer/internal/resume"
)

func setupDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	// Write resume
	r := resume.Resume{
		Name:       "张三",
		TotalYears: 5,
		Skills:     []string{"Go", "Redis"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 3, TechStack: []string{"Go", "gRPC"}},
		},
	}
	data, _ := json.MarshalIndent(r, "", "  ")
	os.WriteFile(filepath.Join(dir, "resume.json"), data, 0644)
	return dir
}

func TestRun_NewQuestions(t *testing.T) {
	dir := setupDir(t)
	output, err := Run(dir, Input{
		Round: 1,
		Questions: []Question{
			{Title: "channel 实现", Topic: "channel", Tags: []string{"Go"}, Difficulty: 3, Result: bank.Correct},
			{Title: "Redis 分布式锁", Topic: "distributed-lock", Tags: []string{"Redis"}, Difficulty: 3, Result: bank.Wrong},
		},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if output.Committed != 2 {
		t.Errorf("Committed = %d, want 2", output.Committed)
	}
	if output.NewTotal != 2 {
		t.Errorf("NewTotal = %d, want 2", output.NewTotal)
	}
	if len(output.IDs) != 2 {
		t.Errorf("len(IDs) = %d, want 2", len(output.IDs))
	}
	// Verify bank.json was written
	b, err := bank.Load(dir)
	if err != nil {
		t.Fatalf("Load bank: %v", err)
	}
	if len(b.Questions) != 2 {
		t.Errorf("len(Questions) = %d, want 2", len(b.Questions))
	}
	// Verify index.md was written
	if _, err := os.Stat(filepath.Join(dir, "index.md")); err != nil {
		t.Errorf("index.md not found: %v", err)
	}
}

func TestRun_ReviewMode(t *testing.T) {
	dir := setupDir(t)
	// First commit
	output1, err := Run(dir, Input{
		Round: 1,
		Questions: []Question{
			{Title: "channel 实现", Topic: "channel", Tags: []string{"Go"}, Difficulty: 3, Result: bank.Wrong},
		},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	// Review: update result
	output2, err := Run(dir, Input{
		Round: 2,
		Questions: []Question{
			{ID: output1.IDs[0], Result: bank.Correct}, // review mode, no tags needed
		},
	})
	if err != nil {
		t.Fatalf("Run review: %v", err)
	}
	if output2.NewTotal != 1 {
		t.Errorf("NewTotal = %d, want 1 (should update, not add)", output2.NewTotal)
	}
	// Verify result was updated
	b, _ := bank.Load(dir)
	if b.Questions[0].Result != bank.Correct {
		t.Errorf("Result = %q, want %q", b.Questions[0].Result, bank.Correct)
	}
	if b.Questions[0].Round != 2 {
		t.Errorf("Round = %d, want 2", b.Questions[0].Round)
	}
}

func TestRun_InvalidTag(t *testing.T) {
	dir := setupDir(t)
	_, err := Run(dir, Input{
		Round: 1,
		Questions: []Question{
			{Title: "test", Topic: "test", Tags: []string{"InvalidTech"}, Difficulty: 3, Result: bank.Correct},
		},
	})
	if err == nil {
		t.Error("expected error for invalid tag")
	}
}

func TestRun_InvalidReviewID(t *testing.T) {
	dir := setupDir(t)
	_, err := Run(dir, Input{
		Round: 1,
		Questions: []Question{
			{ID: 999, Result: bank.Correct},
		},
	})
	if err == nil {
		t.Error("expected error for non-existent ID")
	}
}

func TestRun_MultipleRounds(t *testing.T) {
	dir := setupDir(t)
	// Round 1
	Run(dir, Input{
		Round: 1,
		Questions: []Question{
			{Title: "Q1", Topic: "t1", Tags: []string{"Go"}, Difficulty: 3, Result: bank.Correct},
		},
	})
	// Round 2
	output, err := Run(dir, Input{
		Round: 2,
		Questions: []Question{
			{Title: "Q2", Topic: "t2", Tags: []string{"Redis"}, Difficulty: 3, Result: bank.Wrong},
		},
	})
	if err != nil {
		t.Fatalf("Run round 2: %v", err)
	}
	if output.NewTotal != 2 {
		t.Errorf("NewTotal = %d, want 2", output.NewTotal)
	}
}

func TestRun_WeakTopics(t *testing.T) {
	dir := setupDir(t)
	output, _ := Run(dir, Input{
		Round: 1,
		Questions: []Question{
			{Title: "Q1", Topic: "go", Tags: []string{"Go"}, Difficulty: 3, Result: bank.Wrong},
			{Title: "Q2", Topic: "go", Tags: []string{"Go"}, Difficulty: 3, Result: bank.Wrong},
			{Title: "Q3", Topic: "go", Tags: []string{"Go"}, Difficulty: 3, Result: bank.Correct},
		},
	})
	// go: 1/3 = 0.33 < 0.6, >= 2 questions => weak
	found := false
	for _, w := range output.WeakTopics {
		if w == "go" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'go' in weakTopics, got %v", output.WeakTopics)
	}
}

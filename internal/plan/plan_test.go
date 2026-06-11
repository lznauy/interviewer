package plan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/lznauy/interviewer/internal/bank"
	"github.com/lznauy/interviewer/internal/resume"
)

func setupDir(t *testing.T, r resume.Resume, b *bank.Bank) string {
	t.Helper()
	dir := t.TempDir()
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "resume.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
	if b != nil {
		data, err = json.MarshalIndent(b, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "bank.json"), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func baseResume() resume.Resume {
	return resume.Resume{
		Name:       "张三",
		TotalYears: 5,
		IsCS:       true,
		Skills:     []string{"Go", "Redis", "Docker"},
		Projects: []resume.Project{
			{Name: "IM", Depth: 3, TechStack: []string{"Go", "gRPC"}},
			{Name: "调度", Depth: 2, TechStack: []string{"Go", "Kubernetes"}},
		},
	}
}

func TestRun_EmptyBank(t *testing.T) {
	dir := setupDir(t, baseResume(), nil)
	output, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(output.Tasks) == 0 {
		t.Error("expected non-empty tasks")
	}
	total := 0
	for _, task := range output.Tasks {
		total += task.Count
		if task.Count != len(task.Difficulty) {
			t.Errorf("skill %s: count %d != len(difficulty) %d", task.Skill, task.Count, len(task.Difficulty))
		}
	}
	if total != TotalSlots {
		t.Errorf("total slots = %d, want %d", total, TotalSlots)
	}
}

func TestRun_WithBank(t *testing.T) {
	r := baseResume()
	b := &bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Title: "Q1", Topic: "channel", Tags: []string{"Go"}, Result: bank.Correct, Round: 1},
			{ID: 2, Title: "Q2", Topic: "sync", Tags: []string{"Go"}, Result: bank.Wrong, Round: 1},
		},
	}
	dir := setupDir(t, r, b)
	output, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(output.Tasks) == 0 {
		t.Error("expected non-empty tasks")
	}
	total := 0
	for _, task := range output.Tasks {
		total += task.Count
	}
	if total != TotalSlots {
		t.Errorf("total slots = %d, want %d", total, TotalSlots)
	}
}

func TestRun_TotalSlotsAlwaysTen(t *testing.T) {
	r := resume.Resume{
		Name: "A", TotalYears: 5, IsCS: true,
		Skills: []string{"Go", "Redis", "MySQL", "Docker"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 3, TechStack: []string{"Go", "gRPC"}},
		},
	}
	b := &bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Topic: "channel", Tags: []string{"Go"}, Result: bank.Correct},
		},
	}
	dir := setupDir(t, r, b)
	output, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	total := 0
	for _, task := range output.Tasks {
		total += task.Count
	}
	if total != 10 {
		t.Errorf("total slots = %d, want 10", total)
	}
}

func TestRun_SkillsInVocabulary(t *testing.T) {
	dir := setupDir(t, baseResume(), nil)
	output, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	vocab := map[string]bool{
		"Go": true, "Redis": true, "Docker": true,
		"gRPC": true, "Kubernetes": true,
	}
	for _, task := range output.Tasks {
		if !vocab[task.Skill] {
			t.Errorf("skill %s not in vocabulary", task.Skill)
		}
	}
}

func TestRun_NewSkillsGetSlots(t *testing.T) {
	r := resume.Resume{
		Name: "A", TotalYears: 5, IsCS: true,
		Skills: []string{"Go", "Python", "Docker"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 3, TechStack: []string{"Go"}},
		},
	}
	// Only Go has questions, Python and Docker are new
	b := &bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Topic: "q", Tags: []string{"Go"}, Result: bank.Correct},
		},
	}
	dir := setupDir(t, r, b)
	output, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	skillMap := make(map[string]int)
	for _, task := range output.Tasks {
		skillMap[task.Skill] = task.Count
	}
	if skillMap["Python"] == 0 && skillMap["Docker"] == 0 {
		t.Error("expected new skills to get slots")
	}
}

func TestRun_WeakSkillsGetEasierQuestions(t *testing.T) {
	r := resume.Resume{
		Name: "A", TotalYears: 5, IsCS: true,
		Skills: []string{"Go"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 3, TechStack: []string{"Go"}},
		},
	}
	questions := []bank.Question{}
	for i := 1; i <= 5; i++ {
		questions = append(questions, bank.Question{
			ID: i, Topic: "Go", Tags: []string{"Go"}, Result: bank.Wrong,
		})
	}
	b := &bank.Bank{Questions: questions}
	dir := setupDir(t, r, b)
	output, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, task := range output.Tasks {
		if task.Skill == "Go" {
			for _, d := range task.Difficulty {
				if d > 2 {
					t.Errorf("weak skill (correctRate<0.3) should have difficulty <= 2, got %d", d)
				}
			}
		}
	}
}

func TestRun_StrongSkillsGetHarderQuestions(t *testing.T) {
	r := resume.Resume{
		Name: "A", TotalYears: 5, IsCS: true,
		Skills: []string{"Go"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 3, TechStack: []string{"Go"}},
		},
	}
	questions := []bank.Question{}
	for i := 1; i <= 10; i++ {
		questions = append(questions, bank.Question{
			ID: i, Topic: "Go", Tags: []string{"Go"}, Result: bank.Correct,
		})
	}
	b := &bank.Bank{Questions: questions}
	dir := setupDir(t, r, b)
	output, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, task := range output.Tasks {
		if task.Skill == "Go" {
			for _, d := range task.Difficulty {
				if d < 4 {
					t.Errorf("strong skill (correctRate>=0.7) should have difficulty >= 4, got %d", d)
				}
			}
		}
	}
}

func TestRun_ManyNewSkillsCapped(t *testing.T) {
	r := resume.Resume{
		Name: "A", TotalYears: 5, IsCS: true,
		Skills: []string{"Go", "Python", "Docker", "Redis", "MySQL"},
		Projects: []resume.Project{
			{Name: "p1", Depth: 3, TechStack: []string{"Go"}},
		},
	}
	// All skills are new (no bank)
	dir := setupDir(t, r, nil)
	output, err := Run(dir)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	total := 0
	for _, task := range output.Tasks {
		total += task.Count
	}
	if total != TotalSlots {
		t.Errorf("total slots = %d, want %d", total, TotalSlots)
	}
}

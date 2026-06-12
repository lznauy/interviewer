package bank

import (
	"os"
	"path/filepath"
	"testing"
)

func setupTestBank(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	b := &Bank{
		ID:        "test-2026",
		Created:   "2026-01-01",
		ResumeRef: "resume.json",
		Questions: []Question{
			{ID: 1, Title: "channel 实现", Topic: "channel", Tags: []string{"Go"}, Difficulty: 3, Result: Correct, Round: 1, Date: "2026-01-01"},
			{ID: 2, Title: "sync.Map 原理", Topic: "sync", Tags: []string{"Go"}, Difficulty: 3, Result: Wrong, Round: 1, Date: "2026-01-01"},
			{ID: 3, Title: "MVCC 事务", Topic: "mysql", Tags: []string{"MySQL"}, Difficulty: 3, Result: Partial, Round: 1, Date: "2026-01-01"},
			{ID: 4, Title: "分布式锁", Topic: "distributed-lock", Tags: []string{"Redis"}, Difficulty: 3, Result: Wrong, Round: 1, Date: "2026-01-01"},
			{ID: 5, Title: "Pod 生命周期", Topic: "pod", Tags: []string{"Kubernetes"}, Difficulty: 3, Result: Skipped, Round: 1, Date: "2026-01-01"},
		},
	}
	if err := b.Save(dir); err != nil {
		t.Fatalf("Save: %v", err)
	}
	return dir
}

func TestLoad(t *testing.T) {
	dir := setupTestBank(t)
	b, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if b.ID != "test-2026" {
		t.Errorf("ID = %q, want %q", b.ID, "test-2026")
	}
	if len(b.Questions) != 5 {
		t.Errorf("len(Questions) = %d, want 5", len(b.Questions))
	}
}

func TestLoad_NotFound(t *testing.T) {
	dir := t.TempDir()
	_, err := Load(dir)
	if err == nil {
		t.Error("expected error for missing bank.json")
	}
}

func TestSave(t *testing.T) {
	dir := t.TempDir()
	b := &Bank{ID: "new", Questions: []Question{{ID: 1, Title: "test"}}}
	if err := b.Save(dir); err != nil {
		t.Fatalf("Save: %v", err)
	}
	// Verify file exists
	if _, err := os.Stat(filepath.Join(dir, "bank.json")); err != nil {
		t.Fatalf("bank.json not found: %v", err)
	}
	// Reload and verify
	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.ID != "new" {
		t.Errorf("ID = %q, want %q", loaded.ID, "new")
	}
}

func TestNextID(t *testing.T) {
	tests := []struct {
		name      string
		questions []Question
		want      int
	}{
		{"empty", nil, 1},
		{"single", []Question{{ID: 1}}, 2},
		{"sequential", []Question{{ID: 1}, {ID: 2}, {ID: 3}}, 4},
		{"gap", []Question{{ID: 1}, {ID: 5}}, 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &Bank{Questions: tt.questions}
			b.InitMaxID() // 初始化缓存
			if got := b.NextID(); got != tt.want {
				t.Errorf("NextID() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestNextID_AfterAddQuestion(t *testing.T) {
	b := &Bank{}
	b.InitMaxID()
	if got := b.NextID(); got != 1 {
		t.Errorf("NextID() = %d, want 1", got)
	}
	b.AddQuestion(Question{ID: 1, Title: "q1"})
	if got := b.NextID(); got != 2 {
		t.Errorf("NextID() after add = %d, want 2", got)
	}
	b.AddQuestion(Question{ID: 5, Title: "q5"})
	if got := b.NextID(); got != 6 {
		t.Errorf("NextID() after add gap = %d, want 6", got)
	}
}

func TestCorrectRate(t *testing.T) {
	tests := []struct {
		name      string
		questions []Question
		want      float64
	}{
		{"empty", nil, 0},
		{"all_correct", []Question{{Result: Correct}, {Result: Correct}}, 1.0},
		{"all_wrong", []Question{{Result: Wrong}, {Result: Wrong}}, 0.0},
		{"mixed", []Question{{Result: Correct}, {Result: Wrong}, {Result: Partial}}, 1.0 / 3},
		{"skipped_excluded", []Question{{Result: Correct}, {Result: Skipped}}, 1.0},
		{"all_skipped", []Question{{Result: Skipped}, {Result: Skipped}}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &Bank{Questions: tt.questions}
			got := b.CorrectRate()
			if got != tt.want {
				t.Errorf("CorrectRate() = %f, want %f", got, tt.want)
			}
		})
	}
}

func TestWeakTopics(t *testing.T) {
	dir := setupTestBank(t)
	b, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	weak := b.WeakTopics()
	// channel: 1/1 = 1.0 (not weak, only 1 question)
	// sync: 0/1 = 0.0 (not weak, only 1 question)
	// mysql: 0/1 = 0.0 (not weak, only 1 question)
	// distributed-lock: 0/1 = 0.0 (not weak, only 1 question)
	// pod: skipped, not counted
	// No topic has >= 2 questions, so no weak topics
	if len(weak) != 0 {
		t.Errorf("WeakTopics() = %v, want empty", weak)
	}
}

func TestWeakTopics_WithWeakTopic(t *testing.T) {
	b := &Bank{
		Questions: []Question{
			{ID: 1, Topic: "go", Result: Correct},
			{ID: 2, Topic: "go", Result: Wrong},
			{ID: 3, Topic: "go", Result: Wrong},
		},
	}
	weak := b.WeakTopics()
	if len(weak) != 1 || weak[0] != "go" {
		t.Errorf("WeakTopics() = %v, want [go]", weak)
	}
}

func TestExistingTitles(t *testing.T) {
	dir := setupTestBank(t)
	b, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	titles := b.ExistingTitles()
	if len(titles) != 5 {
		t.Errorf("len(ExistingTitles()) = %d, want 5", len(titles))
	}
}

func TestTopicStatsList(t *testing.T) {
	dir := setupTestBank(t)
	b, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	stats := b.TopicStatsList()
	if len(stats) != 4 { // pod is skipped, not counted
		t.Errorf("len(TopicStatsList()) = %d, want 4", len(stats))
	}
	// Find channel stats
	for _, s := range stats {
		if s.Topic == "channel" {
			if s.Total != 1 || s.Correct != 1 || s.Rate != 1.0 {
				t.Errorf("channel stats = %+v, want Total=1 Correct=1 Rate=1.0", s)
			}
		}
	}
}

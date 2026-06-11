package dedup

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

func TestRun_NoBank(t *testing.T) {
	dir := t.TempDir()
	items, err := Run(dir, []string{"test1", "test2"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len = %d, want 2", len(items))
	}
	for _, item := range items {
		if item.Duplicate {
			t.Error("expected no duplicates when no bank exists")
		}
	}
}

func TestRun_ExactMatch(t *testing.T) {
	dir := t.TempDir()
	writeBank(t, dir, bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Title: "channel 底层实现"},
		},
	})
	items, err := Run(dir, []string{"channel 底层实现"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !items[0].Duplicate {
		t.Error("expected duplicate for exact match")
	}
}

func TestRun_Similar(t *testing.T) {
	dir := t.TempDir()
	writeBank(t, dir, bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Title: "channel 底层实现与有/无缓冲区别"},
		},
	})
	items, err := Run(dir, []string{"channel 底层实现"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if items[0].Duplicate {
		t.Error("expected not duplicate (below 0.8 threshold)")
	}
	if !items[0].Suspicious {
		t.Error("expected suspicious (above 0.5 threshold)")
	}
}

func TestRun_NoMatch(t *testing.T) {
	dir := t.TempDir()
	writeBank(t, dir, bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Title: "Redis 分布式锁"},
		},
	})
	items, err := Run(dir, []string{"Go GMP 调度"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if items[0].Duplicate || items[0].Suspicious {
		t.Error("expected no match for completely different titles")
	}
}

func TestRun_EmptyTitles(t *testing.T) {
	dir := t.TempDir()
	writeBank(t, dir, bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Title: "test"},
		},
	})
	items, err := Run(dir, []string{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("len = %d, want 0", len(items))
	}
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		input string
		min   int // minimum expected tokens
	}{
		{"Go channel 实现", 3},
		{"", 0},
		{"hello", 1},
	}
	for _, tt := range tests {
		tokens := tokenize(tt.input)
		if len(tokens) < tt.min {
			t.Errorf("tokenize(%q) = %d tokens, want >= %d", tt.input, len(tokens), tt.min)
		}
	}
}

func TestJaccardSimilarity(t *testing.T) {
	tests := []struct {
		a, b string
		min  float64
	}{
		{"hello", "hello", 1.0},
		{"hello", "world", 0.0},
		{"Go channel", "Go channel", 1.0}, // identical
	}
	for _, tt := range tests {
		sim := jaccardSimilarity(tt.a, tt.b)
		if sim < tt.min {
			t.Errorf("jaccard(%q, %q) = %f, want >= %f", tt.a, tt.b, sim, tt.min)
		}
	}
}

func TestLCS(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"abc", "abc", 3},
		{"abc", "xyz", 0},
		{"abcde", "xbcdf", 3},  // "bcd" is longest common substring
		{"hello world", "world hello", 5}, // "hello" or "world" = 5
	}
	for _, tt := range tests {
		got := longestCommonSubstring(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("lcs(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

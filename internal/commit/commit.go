package commit

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lznauy/interviewer/internal/bank"
	"github.com/lznauy/interviewer/internal/resume"
)

// Input is the round result submitted by the LLM.
type Input struct {
	Round     int        `json:"round"`
	Questions []Question `json:"questions"`
}

// Question is a single answered question.
type Question struct {
	ID         int         `json:"id,omitempty"`          // 非零 → 覆盖已有题目（review mode）
	Title      string      `json:"title"`
	Topic      string      `json:"topic"`
	Tags       []string    `json:"tags"`
	Difficulty int         `json:"difficulty"`
	Result     bank.Result `json:"result"`
}

// Output is the result of a successful commit.
type Output struct {
	Committed   int      `json:"committed"`
	IDs         []int    `json:"ids"`
	NewTotal    int      `json:"newTotal"`
	CorrectRate float64  `json:"correctRate"`
	WeakTopics  []string `json:"weakTopics"`
}

// Run commits a round of questions to bank.json and regenerates index.md.
func Run(dir string, input Input) (*Output, error) {
	r, err := resume.Load(dir)
	if err != nil {
		return nil, fmt.Errorf("无法读取 resume.json: %w", err)
	}
	vocab := r.Vocabulary()

	// Validate tags for new questions (skip for review mode updates)
	for i, q := range input.Questions {
		if q.ID > 0 {
			continue // review mode: updating existing question, skip tag check
		}
		for _, tag := range q.Tags {
			if !vocab[tag] {
				return nil, fmt.Errorf("question %d: tag '%s' 不在 vocabulary 中", i, tag)
			}
		}
	}

	// Load bank
	b, err := bank.Load(dir)
	if err != nil {
		// Create new bank
		b = &bank.Bank{
			ID:        "interview-" + time.Now().Format("2006"),
			Created:   time.Now().Format("2006-01-02"),
			ResumeRef: "resume.json",
			Questions: []bank.Question{},
		}
	}

	// Process questions: update existing (if ID provided) or append new
	nextID := b.NextID()
	ids := make([]int, len(input.Questions))
	today := time.Now().Format("2006-01-02")
	for i, q := range input.Questions {
		if q.ID > 0 {
			// Review mode: find and update existing question
			found := false
			for j := range b.Questions {
				if b.Questions[j].ID == q.ID {
					b.Questions[j].Result = q.Result
					b.Questions[j].Round = input.Round
					b.Questions[j].Date = today
					ids[i] = q.ID
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("question ID %d 不存在", q.ID)
			}
		} else {
			// New question: append
			id := nextID
			nextID++
			b.Questions = append(b.Questions, bank.Question{
				ID:         id,
				Title:      q.Title,
				Topic:      q.Topic,
				Tags:       q.Tags,
				Difficulty: q.Difficulty,
				Result:     q.Result,
				Round:      input.Round,
				Date:       today,
			})
			ids[i] = id
		}
	}

	// Save bank
	if err := b.Save(dir); err != nil {
		return nil, fmt.Errorf("保存 bank.json 失败: %w", err)
	}

	// Rebuild index.md
	if err := buildIndex(dir, b); err != nil {
		return nil, fmt.Errorf("重建 index.md 失败: %w", err)
	}

	return &Output{
		Committed:   len(input.Questions),
		IDs:         ids,
		NewTotal:    len(b.Questions),
		CorrectRate: b.CorrectRate(),
		WeakTopics:  b.WeakTopics(),
	}, nil
}

func buildIndex(dir string, b *bank.Bank) error {
	var sb strings.Builder
	sb.WriteString("# 面试题库\n\n")
	sb.WriteString("| # | 问题 | 主题 | 难度 | 结果 |\n")
	sb.WriteString("|---|------|------|------|:---:|\n")

	stars := func(n int) string {
		s := ""
		for i := 0; i < n; i++ {
			s += "⭐"
		}
		return s
	}
	resultMap := map[bank.Result]string{
		bank.Correct: "✅",
		bank.Partial: "⚠️",
		bank.Wrong:   "❌",
		bank.Skipped: "⏭️",
	}

	// Sort by ID
	sorted := make([]bank.Question, len(b.Questions))
	copy(sorted, b.Questions)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].ID < sorted[j].ID
	})

	for _, q := range sorted {
		sb.WriteString(fmt.Sprintf("| Q%d | %s | [%s](topics/%s.md) | %s | %s |\n",
			q.ID, q.Title, q.Topic, q.Topic, stars(q.Difficulty), resultMap[q.Result]))
	}

	return os.WriteFile(filepath.Join(dir, "index.md"), []byte(sb.String()), 0644)
}

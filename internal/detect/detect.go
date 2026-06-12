package detect

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/lznauy/interviewer/internal/bank"
)

// TopicStat is per-topic statistics for a session.
type TopicStat struct {
	Topic   string  `json:"topic"`
	Total   int     `json:"total"`
	Correct int     `json:"correct"`
	Rate    float64 `json:"rate"`
}

// Session is the full summary of a detected interview session.
type Session struct {
	Dir         string      `json:"dir"`
	ID          string      `json:"id"`
	Questions   int         `json:"questions"`
	CorrectRate float64     `json:"correctRate"`
	ResumeRef   string      `json:"resumeRef"`
	WeakTopics  []string    `json:"weakTopics"`
	Topics      []TopicStat `json:"topics"`
}

// Run scans current directory and up to 2 levels deep for interview sessions.
func Run(root string) ([]Session, error) {
	var sessions []Session
	seen := make(map[string]bool)

	for depth := 0; depth <= 2; depth++ {
		pattern := root
		for i := 0; i < depth; i++ {
			pattern = filepath.Join(pattern, "*")
		}
		pattern = filepath.Join(pattern, "bank.json")

		matches, err := filepath.Glob(pattern)
		if err != nil {
			fmt.Fprintf(os.Stderr, "警告: 扫描路径 %s 失败: %v\n", pattern, err)
			continue
		}
		for _, match := range matches {
			dir := filepath.Dir(match)
			if seen[dir] {
				continue
			}
			seen[dir] = true

			b, err := bank.Load(dir)
			if err != nil {
				continue
			}

			topicStats := b.TopicStatsList()
			topics := make([]TopicStat, len(topicStats))
			for i, ts := range topicStats {
				topics[i] = TopicStat{
					Topic:   ts.Topic,
					Total:   ts.Total,
					Correct: ts.Correct,
					Rate:    ts.Rate,
				}
			}

			sessions = append(sessions, Session{
				Dir:         dir,
				ID:          b.ID,
				Questions:   len(b.Questions),
				CorrectRate: b.CorrectRate(),
				ResumeRef:   b.ResumeRef,
				WeakTopics:  b.WeakTopics(),
				Topics:      topics,
			})
		}
	}

	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].Dir < sessions[j].Dir
	})
	return sessions, nil
}

// Output is the full detect command result.
type Output struct {
	Sessions []Session `json:"sessions"`
}

// RunAndFormat runs detection and marshals the result.
func RunAndFormat(dir string) ([]byte, error) {
	sessions, err := Run(dir)
	if err != nil {
		return nil, err
	}
	if sessions == nil {
		sessions = []Session{}
	}
	return json.MarshalIndent(Output{Sessions: sessions}, "", "  ")
}

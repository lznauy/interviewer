package bank

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Result is the outcome of answering a question.
type Result string

const (
	Correct Result = "correct"
	Partial Result = "partial"
	Wrong   Result = "wrong"
	Skipped Result = "skipped"
)

// Question is a single interview question.
type Question struct {
	ID         int      `json:"id"`
	Title      string   `json:"title"`
	Topic      string   `json:"topic"`
	Tags       []string `json:"tags"`
	Difficulty int      `json:"difficulty"`
	Result     Result   `json:"result"`
	Round      int      `json:"round"`
	Date       string   `json:"date"`
}

// Bank is the root structure of bank.json.
type Bank struct {
	ID        string     `json:"id"`
	Created   string     `json:"created"`
	ResumeRef string     `json:"resumeRef"`
	Questions []Question `json:"questions"`
	maxID     int        // 缓存最大 ID，避免每次遍历
}

// Load reads bank.json from the given directory.
func Load(dir string) (*Bank, error) {
	b, err := os.ReadFile(filepath.Join(dir, "bank.json"))
	if err != nil {
		return nil, err
	}
	var bank Bank
	if err := json.Unmarshal(b, &bank); err != nil {
		return nil, err
	}
	// 初始化 maxID 缓存
	bank.InitMaxID()
	return &bank, nil
}

// InitMaxID 初始化 maxID 缓存
func (b *Bank) InitMaxID() {
	b.maxID = 0
	for _, q := range b.Questions {
		if q.ID > b.maxID {
			b.maxID = q.ID
		}
	}
}

// Save writes bank.json to the given directory.
func (b *Bank) Save(dir string) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "bank.json"), data, 0644)
}

// NextID returns the next available question ID.
func (b *Bank) NextID() int {
	return b.maxID + 1
}

// AddQuestion 添加新题目并更新 maxID 缓存
func (b *Bank) AddQuestion(q Question) {
	b.Questions = append(b.Questions, q)
	if q.ID > b.maxID {
		b.maxID = q.ID
	}
}

// CorrectRate returns the overall correct rate.
func (b *Bank) CorrectRate() float64 {
	total, correct := 0, 0
	for _, q := range b.Questions {
		if q.Result == Skipped {
			continue
		}
		total++
		if q.Result == Correct {
			correct++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(correct) / float64(total)
}

// WeakTopics returns topics with correct rate < 0.4 (minimum 2 questions).
func (b *Bank) WeakTopics() []string {
	stats := b.topicStatsMap()
	weak := make([]string, 0)
	for topic, s := range stats {
		if s.total >= 2 && float64(s.correct)/float64(s.total) < 0.4 {
			weak = append(weak, topic)
		}
	}
	return weak
}

// TopicStats is per-topic statistics.
type TopicStats struct {
	Topic   string  `json:"topic"`
	Total   int     `json:"total"`
	Correct int     `json:"correct"`
	Rate    float64 `json:"rate"`
}

// ExistingTitles returns existing question titles for dedup.
func (b *Bank) ExistingTitles() []string {
	titles := make([]string, 0, len(b.Questions))
	for _, q := range b.Questions {
		titles = append(titles, q.Title)
	}
	return titles
}

// topicStat holds per-topic counters (unexported helper).
type topicStat struct {
	total   int
	correct int
}

// topicStatsMap computes per-topic stats, excluding skipped questions.
func (b *Bank) topicStatsMap() map[string]*topicStat {
	stats := make(map[string]*topicStat)
	for _, q := range b.Questions {
		if q.Result == Skipped {
			continue
		}
		if stats[q.Topic] == nil {
			stats[q.Topic] = &topicStat{}
		}
		stats[q.Topic].total++
		if q.Result == Correct {
			stats[q.Topic].correct++
		}
	}
	return stats
}

// TopicStatsList returns per-topic statistics.
func (b *Bank) TopicStatsList() []TopicStats {
	stats := b.topicStatsMap()
	result := make([]TopicStats, 0, len(stats))
	for topic, s := range stats {
		result = append(result, TopicStats{
			Topic:   topic,
			Total:   s.total,
			Correct: s.correct,
			Rate:    float64(s.correct) / float64(s.total),
		})
	}
	return result
}

// SkillStats holds per-skill statistics for plan computation.
type SkillStats struct {
	Asked       int
	CorrectRate float64
}

// SkillStatsMap returns per-skill stats keyed by skill name.
func (b *Bank) SkillStatsMap() map[string]SkillStats {
	stats := b.topicStatsMap()
	result := make(map[string]SkillStats)
	for topic, s := range stats {
		cr := 0.0
		if s.total > 0 {
			cr = float64(s.correct) / float64(s.total)
		}
		result[topic] = SkillStats{
			Asked:       s.total,
			CorrectRate: cr,
		}
	}
	return result
}

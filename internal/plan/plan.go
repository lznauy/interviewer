package plan

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/lznauy/interviewer/internal/bank"
	"github.com/lznauy/interviewer/internal/resume"
)

const TotalSlots = 10

// Task represents one question generation target
type Task struct {
	Skill      string `json:"skill"`
	Count      int    `json:"count"`
	Difficulty []int  `json:"difficulty"`
}

// Output is the plan result
type Output struct {
	Tasks []Task `json:"tasks"`
}

// SkillWeight holds computed weight info for a skill
type SkillWeight struct {
	Skill       string  `json:"skill"`
	BaseW       int     `json:"baseW"`
	Asked       int     `json:"asked"`
	CorrectRate float64 `json:"correctRate"`
	EffectiveW  float64 `json:"effectiveW"`
}

// effectiveWeight applies dynamic decay: higher base weights decay faster
func effectiveWeight(baseW, asked int) float64 {
	return float64(baseW) / (1 + 0.1*float64(asked)*float64(baseW))
}

// Weights returns the computed weight details for all skills (for debugging)
func Weights(dir string) ([]SkillWeight, error) {
	weights, err := computeWeights(dir)
	if err != nil {
		return nil, err
	}
	return weights, nil
}

// computeWeights is the shared helper for Run and Weights
func computeWeights(dir string) ([]SkillWeight, error) {
	b, err := bank.Load(dir)
	if err != nil {
		b = &bank.Bank{}
	}

	f, err := os.ReadFile(filepath.Join(dir, "resume.json"))
	if err != nil {
		return nil, err
	}

	var r resume.Resume
	if err := json.Unmarshal(f, &r); err != nil {
		return nil, err
	}

	vocab := r.Vocabulary()
	statsMap := b.SkillStatsMap()

	var weights []SkillWeight
	for skill := range vocab {
		ts := statsMap[skill]
		asked := ts.Asked
		cr := ts.CorrectRate
		baseW := weightBySkill(skill, r.Skills)
		ew := effectiveWeight(baseW, asked)

		weights = append(weights, SkillWeight{
			Skill:       skill,
			BaseW:       baseW,
			Asked:       asked,
			CorrectRate: math.Round(cr*100) / 100, // 保留两位小数
			EffectiveW:  ew,
		})
	}

	// Sort by effective weight descending
	sort.Slice(weights, func(i, j int) bool {
		return weights[i].EffectiveW > weights[j].EffectiveW
	})

	return weights, nil
}

// Run computes the plan: which skills to ask, how many questions, at what difficulty
func Run(dir string) (Output, error) {
	weights, err := computeWeights(dir)
	if err != nil {
		return Output{}, err
	}

	output := allocate(weights)
	return output, nil
}

// weightBySkill determines base weight from resume
func weightBySkill(skill string, skills []string) int {
	for _, s := range skills {
		if s == skill {
			return 10
		}
	}
	// Tech stack items default to 5
	return 5
}

// allocate distributes TotalSlots across skills
// All skills compete equally by effective weight, no new/old separation
func allocate(weights []SkillWeight) Output {
	var tasks []Task
	remaining := TotalSlots

	if len(weights) == 0 {
		return Output{Tasks: tasks}
	}

	// Compute proportional allocation for all skills
	totalEW := 0.0
	for _, tw := range weights {
		totalEW += tw.EffectiveW
	}

	// Guard against division by zero
	if totalEW <= 0 {
		return Output{Tasks: tasks}
	}

	// Compute allocations
	allocations := make([]int, len(weights))
	totalAllocated := 0
	for i, tw := range weights {
		slots := int(math.Round(float64(remaining) * tw.EffectiveW / totalEW))
		slots = max(slots, 1)
		allocations[i] = slots
		totalAllocated += slots
	}

	// Scale down if over-allocated (reduce from lowest weight first)
	if totalAllocated > remaining {
		for i := len(allocations) - 1; i >= 0 && totalAllocated > remaining; i-- {
			reduce := min(allocations[i], totalAllocated-remaining)
			allocations[i] -= reduce
			totalAllocated -= reduce
		}
	}

	// Apply allocations
	for i, tw := range weights {
		if allocations[i] > 0 {
			diff := difficultyFor(tw, allocations[i])
			tasks = append(tasks, Task{
				Skill:      tw.Skill,
				Count:      allocations[i],
				Difficulty: diff,
			})
			remaining -= allocations[i]
		}
	}

	// Distribute any remaining slots round-robin
	for remaining > 0 && len(tasks) > 0 {
		for i := 0; i < len(tasks) && remaining > 0; i++ {
			tasks[i].Count++
			tasks[i].Difficulty = append(tasks[i].Difficulty, 3)
			remaining--
		}
	}

	return Output{Tasks: tasks}
}

// difficultyFor determines difficulty distribution based on correct rate
// 0-0.3 (or new): 1-2, 0.3-0.7: 3-4, 0.7+: 4-5
func difficultyFor(tw SkillWeight, count int) []int {
	var base int
	switch {
	case tw.Asked == 0 || tw.CorrectRate < 0.3:
		base = 1
	case tw.CorrectRate < 0.7:
		base = 3
	default:
		base = 4
	}

	diffs := make([]int, count)
	for i := range diffs {
		diffs[i] = base + min(i, 1)
	}
	return diffs
}

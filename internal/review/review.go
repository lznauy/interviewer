package review

import (
	"math/rand"

	"github.com/lznauy/interviewer/internal/bank"
)

// ReviewQuestion is a question selected for review
type ReviewQuestion struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Skill string `json:"skill"`
	Topic string `json:"topic"`
}

// Output is the review result
type Output struct {
	Review []ReviewQuestion `json:"review"`
}

// Run selects wrong questions from all rounds for review
func Run(dir string) (Output, error) {
	b, err := bank.Load(dir)
	if err != nil {
		// If bank.json doesn't exist, no questions to review
		return Output{Review: make([]ReviewQuestion, 0)}, nil
	}

	// Collect wrong questions from all rounds
	var wrongQuestions []bank.Question
	for _, q := range b.Questions {
		if q.Result == bank.Wrong {
			wrongQuestions = append(wrongQuestions, q)
		}
	}

	// If no wrong questions, return empty
	if len(wrongQuestions) == 0 {
		return Output{Review: make([]ReviewQuestion, 0)}, nil
	}

	// Shuffle and pick up to 5
	rand.Shuffle(len(wrongQuestions), func(i, j int) {
		wrongQuestions[i], wrongQuestions[j] = wrongQuestions[j], wrongQuestions[i]
	})

	count := 5
	if len(wrongQuestions) < count {
		count = len(wrongQuestions)
	}

	review := make([]ReviewQuestion, 0, count)
	for i := 0; i < count; i++ {
		q := wrongQuestions[i]
		skill := ""
		if len(q.Tags) > 0 {
			skill = q.Tags[0]
		}
		review = append(review, ReviewQuestion{
			ID:    q.ID,
			Title: q.Title,
			Skill: skill,
			Topic: q.Topic,
		})
	}

	return Output{Review: review}, nil
}

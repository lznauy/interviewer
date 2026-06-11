package review

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lznauy/interviewer/internal/bank"
)

func TestRun_NoWrongQuestions(t *testing.T) {
	dir := t.TempDir()
	b := &bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Title: "Q1", Topic: "Go", Tags: []string{"Go"}, Result: bank.Correct, Round: 1},
			{ID: 2, Title: "Q2", Topic: "Go", Tags: []string{"Go"}, Result: bank.Correct, Round: 1},
		},
	}
	b.Save(dir)

	output, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Review) != 0 {
		t.Errorf("expected 0 review questions, got %d", len(output.Review))
	}
}

func TestRun_WrongQuestionsFromAllRounds(t *testing.T) {
	dir := t.TempDir()
	b := &bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Title: "Q1", Topic: "Go", Tags: []string{"Go"}, Result: bank.Wrong, Round: 1},
			{ID: 2, Title: "Q2", Topic: "Go", Tags: []string{"Go"}, Result: bank.Wrong, Round: 2},
			{ID: 3, Title: "Q3", Topic: "Go", Tags: []string{"Go"}, Result: bank.Correct, Round: 2},
		},
	}
	b.Save(dir)

	output, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Should return wrong questions from all rounds (Q1 and Q2)
	if len(output.Review) != 2 {
		t.Errorf("expected 2 review questions, got %d", len(output.Review))
	}
}

func TestRun_LimitTo5(t *testing.T) {
	dir := t.TempDir()
	questions := []bank.Question{}
	for i := 1; i <= 10; i++ {
		questions = append(questions, bank.Question{
			ID:     i,
			Title:  "Q",
			Topic:  "Go",
			Tags:   []string{"Go"},
			Result: bank.Wrong,
			Round:  1,
		})
	}
	b := &bank.Bank{Questions: questions}
	b.Save(dir)

	output, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Review) != 5 {
		t.Errorf("expected 5 review questions, got %d", len(output.Review))
	}
}

func TestRun_LessThan5Wrong(t *testing.T) {
	dir := t.TempDir()
	questions := []bank.Question{
		{ID: 1, Title: "Q1", Topic: "Go", Tags: []string{"Go"}, Result: bank.Wrong, Round: 1},
		{ID: 2, Title: "Q2", Topic: "Go", Tags: []string{"Go"}, Result: bank.Wrong, Round: 1},
	}
	b := &bank.Bank{Questions: questions}
	b.Save(dir)

	output, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Review) != 2 {
		t.Errorf("expected 2 review questions, got %d", len(output.Review))
	}
}

func TestRun_EmptyBank(t *testing.T) {
	dir := t.TempDir()
	b := &bank.Bank{Questions: nil}
	b.Save(dir)

	output, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Review) != 0 {
		t.Errorf("expected 0 review questions, got %d", len(output.Review))
	}
}

func TestRun_MissingBankFile(t *testing.T) {
	dir := t.TempDir()
	// Don't create bank.json - should return empty, not error
	output, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Review) != 0 {
		t.Errorf("expected 0 review questions, got %d", len(output.Review))
	}
}

func TestRun_ReviewQuestionsHaveSkill(t *testing.T) {
	dir := t.TempDir()
	b := &bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Title: "Q1", Topic: "channel", Tags: []string{"Go"}, Result: bank.Wrong, Round: 1},
		},
	}
	b.Save(dir)

	output, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Review) == 0 {
		t.Fatal("expected 1 review question")
	}
	if output.Review[0].Skill != "Go" {
		t.Errorf("expected skill 'Go', got '%s'", output.Review[0].Skill)
	}
	if output.Review[0].Topic != "channel" {
		t.Errorf("expected topic 'channel', got '%s'", output.Review[0].Topic)
	}
}

func TestRun_EmptyTags(t *testing.T) {
	dir := t.TempDir()
	b := &bank.Bank{
		Questions: []bank.Question{
			{ID: 1, Title: "Q1", Topic: "Go", Tags: []string{}, Result: bank.Wrong, Round: 1},
		},
	}
	b.Save(dir)

	output, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Review) != 1 {
		t.Fatalf("expected 1 review question, got %d", len(output.Review))
	}
	if output.Review[0].Skill != "" {
		t.Errorf("expected empty skill, got '%s'", output.Review[0].Skill)
	}
}

func TestRun_NilQuestions(t *testing.T) {
	dir := t.TempDir()
	// Create bank.json with null questions
	os.WriteFile(filepath.Join(dir, "bank.json"), []byte(`{"questions": null}`), 0644)

	output, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(output.Review) != 0 {
		t.Errorf("expected 0 review questions, got %d", len(output.Review))
	}
}

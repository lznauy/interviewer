package resume

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Project represents a single project entry in resume.json.
type Project struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Depth       int      `json:"depth"`
	TechStack   []string `json:"techStack"`
}

// Resume is the structured resume parsed by the LLM.
type Resume struct {
	Name       string    `json:"name"`
	TotalYears int       `json:"totalYears"`
	IsCS       bool      `json:"isCS"`
	Domain     string    `json:"domain"`
	Skills     []string  `json:"skills"`
	Projects   []Project `json:"projects"`
}

// Vocabulary returns the set of all valid tags for question classification.
// vocabulary = skills ∪ all project techStack entries.
func (r *Resume) Vocabulary() map[string]bool {
	vocab := make(map[string]bool)
	for _, s := range r.Skills {
		vocab[s] = true
	}
	for _, p := range r.Projects {
		for _, t := range p.TechStack {
			vocab[t] = true
		}
	}
	return vocab
}

// Load reads and parses resume.json from dir.
func Load(dir string) (*Resume, error) {
	data, err := os.ReadFile(filepath.Join(dir, "resume.json"))
	if err != nil {
		return nil, err
	}
	var r Resume
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

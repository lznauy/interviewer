package check

import (
	"fmt"

	"github.com/lznauy/interviewer/internal/resume"
)

// Result holds the validation outcome.
type Result struct {
	Valid  bool     `json:"valid"`
	Errors []string `json:"errors,omitempty"`
}

// Resume validates resume.json in the given directory.
func Resume(dir string) Result {
	r, err := resume.Load(dir)
	if err != nil {
		return Result{Valid: false, Errors: []string{fmt.Sprintf("无法读取 resume.json: %v", err)}}
	}
	var errs []string

	if r.Name == "" {
		errs = append(errs, "name 为空")
	}
	if r.TotalYears < 0 {
		errs = append(errs, "totalYears 不能为负数")
	}
	if len(r.Skills) == 0 {
		errs = append(errs, "skills 为空")
	}
	for i, p := range r.Projects {
		if p.Name == "" {
			errs = append(errs, fmt.Sprintf("projects[%d].name 为空", i))
		}
		if p.Depth < 1 || p.Depth > 3 {
			errs = append(errs, fmt.Sprintf("projects[%d].depth 值 %d 不在 1-3", i, p.Depth))
		}
		if len(p.TechStack) == 0 {
			errs = append(errs, fmt.Sprintf("projects[%d].techStack 为空", i))
		}
	}

	if len(errs) > 0 {
		return Result{Valid: false, Errors: errs}
	}
	return Result{Valid: true}
}

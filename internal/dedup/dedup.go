package dedup

import (
	"math"
	"strings"

	"github.com/lznauy/interviewer/internal/bank"
)

const (
	duplicateThreshold  = 0.8
	suspiciousThreshold = 0.5
)

// Item is a single dedup check result.
type Item struct {
	Index      int      `json:"index"`
	Duplicate  bool     `json:"duplicate"`
	Suspicious bool     `json:"suspicious,omitempty"`
	Similarity float64  `json:"similarity,omitempty"`
	Matches    []string `json:"matches,omitempty"`
}

// Run checks each new title against existing bank questions.
func Run(dir string, titles []string) ([]Item, error) {
	b, err := bank.Load(dir)
	if err != nil {
		// No bank exists, nothing to check against
		results := make([]Item, len(titles))
		for i := range titles {
			results[i] = Item{Index: i, Duplicate: false}
		}
		return results, nil
	}

	existing := b.ExistingTitles()
	results := make([]Item, len(titles))
	for i, title := range titles {
		bestSim := 0.0
		var bestMatches []string
		for _, exTitle := range existing {
			sim := similarity(title, exTitle)
			if sim > bestSim {
				bestSim = sim
				bestMatches = []string{exTitle}
			} else if sim == bestSim && sim > 0.3 {
				bestMatches = append(bestMatches, exTitle)
			}
		}

		item := Item{Index: i}
		if bestSim >= duplicateThreshold {
			item.Duplicate = true
			item.Similarity = math.Round(bestSim*100) / 100
			item.Matches = dedupMatches(bestMatches)
		} else if bestSim >= suspiciousThreshold {
			item.Suspicious = true
			item.Similarity = math.Round(bestSim*100) / 100
			item.Matches = dedupMatches(bestMatches)
		}
		results[i] = item
	}
	return results, nil
}

func dedupMatches(matches []string) []string {
	if len(matches) > 5 {
		matches = matches[:5]
	}
	return matches
}

// similarity computes a combined score: max(jaccard, lcsRatio).
func similarity(a, b string) float64 {
	j := jaccardSimilarity(a, b)
	l := lcsRatio(a, b)
	if j > l {
		return j
	}
	return l
}

// jaccardSimilarity tokenizes and computes Jaccard index.
func jaccardSimilarity(a, b string) float64 {
	tokensA := tokenize(a)
	tokensB := tokenize(b)
	if len(tokensA) == 0 && len(tokensB) == 0 {
		return 0
	}
	setA := make(map[string]bool)
	for _, t := range tokensA {
		setA[t] = true
	}
	intersection := 0
	for _, t := range tokensB {
		if setA[t] {
			intersection++
		}
	}
	union := len(setA) + len(tokensB) - intersection
	if union == 0 {
		return 0
	}
	return float64(intersection) / float64(union)
}

// lcsRatio is longest common substring length / max length.
func lcsRatio(a, b string) float64 {
	lcs := longestCommonSubstring(a, b)
	maxLen := len(a)
	if len(b) > maxLen {
		maxLen = len(b)
	}
	if maxLen == 0 {
		return 0
	}
	return float64(lcs) / float64(maxLen)
}

func longestCommonSubstring(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 || lb == 0 {
		return 0
	}
	maxLen := 0
	// 滚动数组优化：只用两行，空间复杂度 O(n)
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			if ra[i-1] == rb[j-1] {
				curr[j] = prev[j-1] + 1
				if curr[j] > maxLen {
					maxLen = curr[j]
				}
			} else {
				curr[j] = 0
			}
		}
		prev, curr = curr, prev
		// 重置 curr 为全零
		for k := range curr {
			curr[k] = 0
		}
	}
	return maxLen
}

// tokenize splits Chinese/English text into meaningful tokens.
func tokenize(s string) []string {
	s = strings.ToLower(s)
	// Replace common separators
	s = strings.ReplaceAll(s, "：", " ")
	s = strings.ReplaceAll(s, ":", " ")
	s = strings.ReplaceAll(s, "、", " ")
	s = strings.ReplaceAll(s, "，", " ")
	s = strings.ReplaceAll(s, "。", " ")

	parts := strings.Fields(s)
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		// For CJK text, also extract 2-char bigrams
		runes := []rune(p)
		if len(runes) > 0 {
			result = append(result, p)
			for i := 0; i < len(runes)-1; i++ {
				result = append(result, string(runes[i:i+2]))
			}
		}
	}
	return result
}

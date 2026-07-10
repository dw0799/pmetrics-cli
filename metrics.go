package main

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// Prompt holds one loaded prompt and the file it came from.
type Prompt struct {
	Name string
	Text string
}

// Stats describes the size and repetition of a single prompt.
type Stats struct {
	Name       string  `json:"name"`
	Words      int     `json:"words"`
	Chars      int     `json:"chars"`
	Unique     int     `json:"unique_words"`
	UniqueRate float64 `json:"unique_rate"`
	RepeatRate float64 `json:"repeat_rate"`
}

// Phrase is a repeated two-word phrase and how often it shows up.
type Phrase struct {
	Text  string `json:"text"`
	Count int    `json:"count"`
}

// Tokenize lowercases text and splits it into word tokens.
func Tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// ComputeStats returns size and repetition numbers for one prompt.
func ComputeStats(p Prompt) Stats {
	tokens := Tokenize(p.Text)
	seen := make(map[string]int, len(tokens))
	for _, tok := range tokens {
		seen[tok]++
	}
	bigrams := make(map[string]int, len(tokens))
	for i := 1; i < len(tokens); i++ {
		bigrams[tokens[i-1]+" "+tokens[i]]++
	}
	repeated := 0
	for _, count := range bigrams {
		if count > 1 {
			repeated += count - 1
		}
	}
	stats := Stats{Name: p.Name, Words: len(tokens), Chars: len([]rune(p.Text)), Unique: len(seen)}
	if len(tokens) > 0 {
		stats.UniqueRate = round(float64(len(seen)) / float64(len(tokens)))
		stats.RepeatRate = round(float64(repeated) / float64(len(tokens)))
	}
	return stats
}

// TopPhrases returns the most common repeated bigrams across all prompts.
func TopPhrases(prompts []Prompt, limit int) []Phrase {
	counts := make(map[string]int)
	for _, p := range prompts {
		tokens := Tokenize(p.Text)
		for i := 1; i < len(tokens); i++ {
			counts[tokens[i-1]+" "+tokens[i]]++
		}
	}
	phrases := make([]Phrase, 0, len(counts))
	for text, count := range counts {
		if count > 1 {
			phrases = append(phrases, Phrase{Text: text, Count: count})
		}
	}
	sort.Slice(phrases, func(i, j int) bool {
		if phrases[i].Count != phrases[j].Count {
			return phrases[i].Count > phrases[j].Count
		}
		return phrases[i].Text < phrases[j].Text
	})
	if limit > 0 && len(phrases) > limit {
		phrases = phrases[:limit]
	}
	return phrases
}

// LoadPrompts reads every regular file in dir as a single prompt.
func LoadPrompts(dir string) ([]Prompt, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	prompts := make([]Prompt, 0, len(names))
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		prompts = append(prompts, Prompt{Name: name, Text: string(raw)})
	}
	return prompts, nil
}

// round trims a ratio to three decimals so tables stay stable.
func round(v float64) float64 {
	return math.Round(v*1000) / 1000
}

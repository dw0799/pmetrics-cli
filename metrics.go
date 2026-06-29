package main

import (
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

// Tokenize lowercases text and splits it into word tokens.
func Tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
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

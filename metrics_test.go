package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestTokenize(t *testing.T) {
	got := Tokenize("Retry the upstream, retry!")
	want := []string{"retry", "the", "upstream", "retry"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestComputeStats(t *testing.T) {
	stats := ComputeStats(Prompt{Name: "loop.txt", Text: "timeout timeout timeout again"})
	if stats.Words != 4 {
		t.Errorf("Words = %d, want 4", stats.Words)
	}
	if stats.Unique != 2 {
		t.Errorf("Unique = %d, want 2", stats.Unique)
	}
	if stats.UniqueRate != 0.5 {
		t.Errorf("UniqueRate = %v, want 0.5", stats.UniqueRate)
	}
	if stats.RepeatRate != 0.25 {
		t.Errorf("RepeatRate = %v, want 0.25", stats.RepeatRate)
	}
}

func TestTopPhrases(t *testing.T) {
	prompts := []Prompt{
		{Name: "a.txt", Text: "upstream timed out again"},
		{Name: "b.txt", Text: "upstream timed out slowly"},
	}
	phrases := TopPhrases(prompts, 5)
	if len(phrases) != 2 {
		t.Fatalf("got %d phrases, want 2", len(phrases))
	}
	if phrases[0].Text != "timed out" || phrases[0].Count != 2 {
		t.Errorf("first phrase = %+v, want timed out x2", phrases[0])
	}
	if got := TopPhrases(prompts, 1); len(got) != 1 {
		t.Errorf("limit ignored: got %d phrases", len(got))
	}
}

func TestLoadPrompts(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{"b.txt": "beta text", "a.txt": "alpha text", ".hidden": "skip me"}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	prompts, err := LoadPrompts(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 2 {
		t.Fatalf("got %d prompts, want 2", len(prompts))
	}
	if prompts[0].Name != "a.txt" || prompts[1].Name != "b.txt" {
		t.Errorf("files not sorted: %q %q", prompts[0].Name, prompts[1].Name)
	}
}

func TestRunJSON(t *testing.T) {
	dir := t.TempDir()
	body := "retry the call retry the call"
	if err := os.WriteFile(filepath.Join(dir, "p.txt"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := run([]string{"--json", "--top", "1", dir}, &buf); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err := json.Unmarshal(buf.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Prompts) != 1 || report.Prompts[0].Words != 6 {
		t.Fatalf("unexpected prompts: %+v", report.Prompts)
	}
	if len(report.Phrases) != 1 || report.Phrases[0].Text != "retry the" {
		t.Fatalf("unexpected phrases: %+v", report.Phrases)
	}
}

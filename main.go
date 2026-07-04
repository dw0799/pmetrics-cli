package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "pmetrics:", err)
		os.Exit(1)
	}
}

// Report is the whole result of one pmetrics run.
type Report struct {
	Dir     string   `json:"dir"`
	Prompts []Stats  `json:"prompts"`
	Phrases []Phrase `json:"phrases"`
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("pmetrics", flag.ContinueOnError)
	top := fs.Int("top", 5, "number of repeated phrases to report")
	minWords := fs.Int("min-words", 0, "skip prompts shorter than this")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *top < 0 {
		return fmt.Errorf("--top must be zero or greater")
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: pmetrics [flags] <prompt-dir>")
	}
	dir := fs.Arg(0)
	prompts, err := LoadPrompts(dir)
	if err != nil {
		return err
	}
	report := Report{Dir: dir}
	for _, p := range prompts {
		stats := ComputeStats(p)
		if stats.Words < *minWords {
			continue
		}
		report.Prompts = append(report.Prompts, stats)
	}
	report.Phrases = TopPhrases(prompts, *top)
	if *asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	writeTable(out, report)
	return nil
}

// writeTable prints the report as a fixed-width table plus a phrase list.
func writeTable(out io.Writer, report Report) {
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PROMPT\tWORDS\tUNIQUE\tREPEAT")
	for _, stats := range report.Prompts {
		fmt.Fprintf(tw, "%s\t%d\t%.3f\t%.3f\n", stats.Name, stats.Words, stats.UniqueRate, stats.RepeatRate)
	}
	tw.Flush()
	if len(report.Phrases) == 0 {
		return
	}
	fmt.Fprintln(out, "\nTOP PHRASES")
	for _, phrase := range report.Phrases {
		fmt.Fprintf(out, "%3d  %s\n", phrase.Count, phrase.Text)
	}
}

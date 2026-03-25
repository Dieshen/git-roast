package main

import (
	"context"
	"fmt"
	"os"
	"time"

	flag "github.com/spf13/pflag"

	gitanalysis "github.com/Dieshen/git-roast/git"
	"github.com/Dieshen/git-roast/provider"
	"github.com/Dieshen/git-roast/report"
)

var version = "0.1.0"

func main() {
	providerName := flag.StringP("provider", "p", "", "LLM provider: claude, openai, gemini, openrouter (auto-detects from env)")
	severity := flag.StringP("severity", "s", "normal", "Roast severity: gentle, normal, brutal")
	format := flag.StringP("format", "f", "terminal", "Output format: terminal, markdown, json")
	model := flag.StringP("model", "m", "", "Override default model for provider")
	showVersion := flag.BoolP("version", "v", false, "Print version and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `git-roast v%s — Roast your git history with AI

  Usage:
    git-roast [flags] [repo-path]

  Arguments:
    repo-path    Path to git repository (default: current directory)

  Flags:
  `, version)
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, `
  Environment Variables:
    ANTHROPIC_API_KEY     For --provider claude
    OPENAI_API_KEY        For --provider openai
    GEMINI_API_KEY        For --provider gemini
    OPENROUTER_API_KEY    For --provider openrouter

  Examples:
    git-roast                              # Roast current repo, auto-detect provider
    git-roast --severity brutal .          # Maximum pain
    git-roast --provider claude --format markdown ~/my-project
    git-roast --provider openrouter --model meta-llama/llama-4-maverick .
  `)
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("git-roast v%s\n", version)
		os.Exit(0)
	}

	repoPath := "."
	if flag.NArg() > 0 {
		repoPath = flag.Arg(0)
	}

	// Analyze
	fmt.Printf("Analyzing %s...\n", repoPath)
	analysis, err := gitanalysis.Analyze(repoPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error analyzing repo: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d commits, %d contributors, %d TODOs\n",
		analysis.TotalCommits, len(analysis.Contributors), len(analysis.StaleTodos))

	// Create provider
	p, err := provider.New(*providerName, *model)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Roast with spinner
	fmt.Printf("Roasting with %s (%s severity)...", p.Name(), *severity)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	done := make(chan struct{})
	var roast *provider.Roast
	var roastErr error

	go func() {
		roast, roastErr = p.Roast(ctx, analysis, *severity)
		close(done)
	}()

	// Spinner
	spinner := []string{"🌶️ ", "🔥", "💀", "😈"}
	i := 0
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

loop:
	for {
		select {
		case <-done:
			fmt.Print("\r\033[K") // Clear the spinner line
			break loop
		case <-ticker.C:
			fmt.Printf("\r%s Roasting with %s (%s severity)...",
				spinner[i%len(spinner)], p.Name(), *severity)
			i++
		}
	}

	if roastErr != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", roastErr)
		os.Exit(1)
	}

	// Render
	r := toReport(roast)
	output, err := report.Render(r, *format, analysis.RepoName, p.Name())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(output)
}

func toReport(r *provider.Roast) *report.Roast {
	sections := make([]report.Section, len(r.Sections))
	for i, s := range r.Sections {
		sections[i] = report.Section{
			Title:    s.Title,
			Grade:    s.Grade,
			Comments: s.Comments,
		}
	}
	return &report.Roast{
		Grade:      r.Grade,
		Summary:    r.Summary,
		Sections:   sections,
		Compliment: r.Compliment,
	}
}

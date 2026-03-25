package provider

import (
	"fmt"
	"strings"

	"github.com/Dieshen/git-roast/git"
)

func BuildPrompt(analysis *git.Analysis, severity string) string {
	var b strings.Builder

	// System-level instruction
	tone := map[string]string{
		"gentle": "You're a friendly senior dev doing a lighthearted code review. Be witty but kind. Use humor, not cruelty.",
		"normal": "You're a sarcastic senior dev roasting a teammate's git history at a team retrospective. Be funny and pointed, but not mean-spirited.",
		"brutal": "You're a ruthless comedy roast comedian who also happens to be a 10x engineer. Hold nothing back. Savage but technically accurate.",
	}

	b.WriteString(tone[severity])
	b.WriteString("\n\n")
	b.WriteString("Analyze this git repository data and produce a Developer Report Card roast.\n\n")

	// Repo overview
	fmt.Fprintf(&b, "## Repository: %s\n", analysis.RepoName)
	fmt.Fprintf(&b, "Total commits: %d\n", analysis.TotalCommits)
	fmt.Fprintf(&b, "Contributors: %d\n\n", len(analysis.Contributors))

	// Contributors
	b.WriteString("## Contributors (by commit count)\n")
	for _, c := range analysis.Contributors {
		fmt.Fprintf(&b, "- %s: %d commits\n", c.Name, c.Commits)
	}
	b.WriteString("\n")

	// Commit messages (last 50 for the prompt)
	b.WriteString("## Recent Commit Messages\n")
	limit := 50
	if len(analysis.Commits) < limit {
		limit = len(analysis.Commits)
	}
	for _, c := range analysis.Commits[:limit] {
		fmt.Fprintf(&b, "- [%s] %s: %s\n", c.Hash, c.Author, c.Message)
	}
	b.WriteString("\n")

	// Commit time histogram
	b.WriteString("## Commits by Hour of Day\n")
	for hour := 0; hour < 24; hour++ {
		if analysis.CommitTimeHist[hour] > 0 {
			fmt.Fprintf(&b, "- %02d:00 — %d commits\n", hour, analysis.CommitTimeHist[hour])
		}
	}
	b.WriteString("\n")

	// TODOs
	if len(analysis.StaleTodos) > 0 {
		b.WriteString("## Stale TODOs/FIXMEs/HACKs\n")
		for _, t := range analysis.StaleTodos {
			fmt.Fprintf(&b, "- [%s] %s:%d — %s\n", t.Type, t.File, t.Line, t.Text)
		}
		b.WriteString("\n")
	}

	// Churn
	b.WriteString("## Most Changed Files (top 20)\n")
	for _, f := range analysis.ChurnFiles {
		fmt.Fprintf(&b, "- %s: %d changes\n", f.Path, f.Changes)
	}
	b.WriteString("\n")

	// Largest files
	b.WriteString("## Largest Source Files\n")
	for _, f := range analysis.LargestFiles {
		fmt.Fprintf(&b, "- %s: %d lines\n", f.Path, f.Lines)
	}
	b.WriteString("\n")

	// Output format instructions
	b.WriteString(`## Your Response

  Respond in this exact JSON format:
  {
    "grade": "A-F letter grade for the overall repo",
    "summary": "One devastating (or kind, depending on severity) one-liner summary",
    "sections": [
      {
        "title": "Commit Messages",
        "grade": "A-F",
        "comments": ["comment 1", "comment 2"]
      },
      {
        "title": "Code Churn",
        "grade": "A-F",
        "comments": ["comment 1", "comment 2"]
      },
      {
        "title": "Stale TODOs",
        "grade": "A-F",
        "comments": ["comment 1", "comment 2"]
      },
      {
        "title": "File Sizes",
        "grade": "A-F",
        "comments": ["comment 1", "comment 2"]
      },
      {
        "title": "Work-Life Balance",
        "grade": "A-F",
        "comments": ["comments about commit time patterns"]
      }
    ],
    "compliment": "One genuinely nice thing about this repo"
  }

  Respond with ONLY the JSON. No markdown, no code fences.`)

	return b.String()
}

// Add this function to prompt.go

func stripCodeFences(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
	}
	if before, ok := strings.CutSuffix(s, "```"); ok {
		s = before
	}
	return strings.TrimSpace(s)
}

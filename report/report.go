package report

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Roast mirrors provider.Roast — we redefine to avoid circular imports
type Roast struct {
	Grade      string    `json:"grade"`
	Summary    string    `json:"summary"`
	Sections   []Section `json:"sections"`
	Compliment string    `json:"compliment"`
}

type Section struct {
	Title    string   `json:"title"`
	Grade    string   `json:"grade"`
	Comments []string `json:"comments"`
}

// ANSI color codes
const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	dim    = "\033[2m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	blue   = "\033[34m"
	cyan   = "\033[36m"
	white  = "\033[37m"
)

func gradeColor(grade string) string {
	switch {
	case strings.HasPrefix(grade, "A"):
		return green
	case strings.HasPrefix(grade, "B"):
		return cyan
	case strings.HasPrefix(grade, "C"):
		return yellow
	case strings.HasPrefix(grade, "D"):
		return red
	case strings.HasPrefix(grade, "F"):
		return red + bold
	default:
		return white
	}
}

func Render(r *Roast, format string, repoName string, provider string) (string, error) {
	switch format {
	case "terminal":
		return renderTerminal(r, repoName, provider), nil
	case "markdown":
		return renderMarkdown(r, repoName, provider), nil
	case "json":
		return renderJSON(r)
	default:
		return "", fmt.Errorf("unknown format: %s", format)
	}
}

func renderTerminal(r *Roast, repoName string, provider string) string {
	var b strings.Builder
	width := 60

	// Header
	b.WriteString("\n")
	b.WriteString(bold + white)
	b.WriteString(strings.Repeat("═", width) + "\n")
	title := fmt.Sprintf("  GIT ROAST — %s", strings.ToUpper(repoName))
	b.WriteString(title)
	b.WriteString(strings.Repeat(" ", max(0, width-len(title))))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("═", width) + "\n")
	b.WriteString(reset)

	// Overall grade
	b.WriteString(fmt.Sprintf("\n  %sOverall Grade: %s%s%s\n",
		dim, gradeColor(r.Grade), bold+r.Grade, reset))
	b.WriteString(fmt.Sprintf("  %s%s%s\n", dim, r.Summary, reset))
	b.WriteString(fmt.Sprintf("  %sRoasted by: %s%s\n\n", dim, provider, reset))

	// Sections
	for _, s := range r.Sections {
		color := gradeColor(s.Grade)
		b.WriteString(fmt.Sprintf("  %s%s[%s]%s %s%s%s\n",
			color, bold, s.Grade, reset,
			bold, s.Title, reset))
		b.WriteString(fmt.Sprintf("  %s%s%s\n", dim, strings.Repeat("─", width-4), reset))
		for _, c := range s.Comments {
			b.WriteString(fmt.Sprintf("  %s• %s%s\n", dim, c, reset))
		}
		b.WriteString("\n")
	}

	// Compliment
	b.WriteString(fmt.Sprintf("  %s%s💚 %s%s\n", green, bold, r.Compliment, reset))
	b.WriteString("\n")
	b.WriteString(bold + white + strings.Repeat("═", width) + reset + "\n\n")

	return b.String()
}

func renderMarkdown(r *Roast, repoName string, provider string) string {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("# Git Roast — %s\n\n", repoName))
	b.WriteString(fmt.Sprintf("**Overall Grade: %s**\n\n", r.Grade))
	b.WriteString(fmt.Sprintf("> %s\n\n", r.Summary))
	b.WriteString(fmt.Sprintf("*Roasted by: %s*\n\n", provider))

	for _, s := range r.Sections {
		b.WriteString(fmt.Sprintf("## [%s] %s\n\n", s.Grade, s.Title))
		for _, c := range s.Comments {
			b.WriteString(fmt.Sprintf("- %s\n", c))
		}
		b.WriteString("\n")
	}

	b.WriteString(fmt.Sprintf("---\n\n**One nice thing:** %s\n", r.Compliment))

	return b.String()
}

func renderJSON(r *Roast) (string, error) {
	out, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshaling JSON: %w", err)
	}
	return string(out), nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

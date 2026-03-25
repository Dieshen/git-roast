package git

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Analysis holds everything we extract from the repo
type Analysis struct {
	RepoName       string
	TotalCommits   int
	Contributors   []Contributor
	Commits        []Commit
	StaleTodos     []Todo
	ChurnFiles     []FileChurn
	LargestFiles   []FileSize
	CommitTimeHist [24]int // commits per hour of day
}

type Contributor struct {
	Name    string
	Commits int
}

type Commit struct {
	Hash    string
	Author  string
	Date    time.Time
	Message string
}

type Todo struct {
	File string
	Line int
	Text string
	Type string // TODO, FIXME, HACK, XXX
}

type FileChurn struct {
	Path    string
	Changes int
}

type FileSize struct {
	Path  string
	Lines int
}

// Analyze runs all the git analysis on the given repo path
func Analyze(repoPath string) (*Analysis, error) {
	absPath, err := filepath.Abs(repoPath)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	a := &Analysis{
		RepoName: filepath.Base(absPath),
	}

	// run all collectors
	if err := a.collectCommits(absPath); err != nil {
		return nil, fmt.Errorf("collecting commits: %w", err)
	}
	if err := a.collectContributors(absPath); err != nil {
		return nil, fmt.Errorf("collecting contributors: %w", err)
	}
	if err := a.collectTodos(absPath); err != nil {
		// Non-fatal — repo might have no TODOs
		a.StaleTodos = nil
	}
	if err := a.collectChurn(absPath); err != nil {
		return nil, fmt.Errorf("collecting churn: %w", err)
	}
	if err := a.collectLargestFiles(absPath); err != nil {
		return nil, fmt.Errorf("collecting file sizes: %w", err)
	}

	return a, nil
}

func runGit(repoPath string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", repoPath}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (a *Analysis) collectCommits(path string) error {
	// Last 500 commits with hash, author, date, message
	out, err := runGit(path, "log", "--format=%H|%an|%aI|%s", "-500")
	if err != nil {
		return err
	}

	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 4)
		if len(parts) < 4 {
			continue
		}
		date, _ := time.Parse(time.RFC3339, parts[2])
		a.Commits = append(a.Commits, Commit{
			Hash:    parts[0][:8],
			Author:  parts[1],
			Date:    date,
			Message: parts[3],
		})
		a.CommitTimeHist[date.Hour()]++
	}
	a.TotalCommits = len(a.Commits)
	return nil
}

func (a *Analysis) collectContributors(path string) error {
	out, err := runGit(path, "shortlog", "-sn", "--no-merges", "HEAD")
	if err != nil {
		return err
	}

	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Format: "  123\tAuthor Name"
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) < 2 {
			continue
		}
		count, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		a.Contributors = append(a.Contributors, Contributor{
			Name:    parts[1],
			Commits: count,
		})
	}
	return nil
}

func (a *Analysis) collectTodos(path string) error {
	// Use grep to find TODOs, FIXMEs, HACKs, XXXs
	cmd := exec.Command("git", "-C", path, "grep", "-n", "-E",
		"(TODO|FIXME|HACK|XXX):", "--", "*.go", "*.rs", "*.py",
		"*.ts", "*.tsx", "*.js", "*.jsx", "*.cs", "*.java")
	out, _ := cmd.Output() // Ignore error — exit code 1 means no matches

	for _, line := range strings.Split(string(out), "\n") {
		if line == "" {
			continue
		}
		// Format: "file:line:text"
		parts := strings.SplitN(line, ":", 3)
		if len(parts) < 3 {
			continue
		}
		lineNum, _ := strconv.Atoi(parts[1])

		todoType := "TODO"
		for _, t := range []string{"FIXME", "HACK", "XXX"} {
			if strings.Contains(parts[2], t) {
				todoType = t
				break
			}
		}

		a.StaleTodos = append(a.StaleTodos, Todo{
			File: parts[0],
			Line: lineNum,
			Text: strings.TrimSpace(parts[2]),
			Type: todoType,
		})
	}
	return nil
}

func (a *Analysis) collectChurn(path string) error {
	// Files with most changes in the log
	out, err := runGit(path, "log", "--format=", "--name-only", "-100")
	if err != nil {
		return err
	}

	counts := make(map[string]int)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		counts[line]++
	}

	for path, count := range counts {
		a.ChurnFiles = append(a.ChurnFiles, FileChurn{Path: path, Changes: count})
	}

	// Sort by most changes (simple bubble sort, small list)
	for i := 0; i < len(a.ChurnFiles); i++ {
		for j := i + 1; j < len(a.ChurnFiles); j++ {
			if a.ChurnFiles[j].Changes > a.ChurnFiles[i].Changes {
				a.ChurnFiles[i], a.ChurnFiles[j] = a.ChurnFiles[j], a.ChurnFiles[i]
			}
		}
	}

	// Top 20
	if len(a.ChurnFiles) > 20 {
		a.ChurnFiles = a.ChurnFiles[:20]
	}
	return nil
}

func (a *Analysis) collectLargestFiles(path string) error {
	// Find tracked files and count lines
	out, err := runGit(path, "ls-files")
	if err != nil {
		return err
	}

	for _, file := range strings.Split(out, "\n") {
		file = strings.TrimSpace(file)
		if file == "" {
			continue
		}

		// Only source files
		ext := filepath.Ext(file)
		switch ext {
		case ".go", ".rs", ".py", ".ts", ".tsx", ".js", ".jsx", ".cs", ".java":
		default:
			continue
		}

		wcCmd := exec.Command("wc", "-l", filepath.Join(path, file))
		wcOut, err := wcCmd.Output()
		if err != nil {
			continue
		}
		parts := strings.Fields(string(wcOut))
		if len(parts) == 0 {
			continue
		}
		lines, _ := strconv.Atoi(parts[0])
		a.LargestFiles = append(a.LargestFiles, FileSize{Path: file, Lines: lines})
	}

	// Sort by most lines
	for i := 0; i < len(a.LargestFiles); i++ {
		for j := i + 1; j < len(a.LargestFiles); j++ {
			if a.LargestFiles[j].Lines > a.LargestFiles[i].Lines {
				a.LargestFiles[i], a.LargestFiles[j] = a.LargestFiles[j], a.LargestFiles[i]
			}
		}
	}

	// Top 10
	if len(a.LargestFiles) > 10 {
		a.LargestFiles = a.LargestFiles[:10]
	}
	return nil
}

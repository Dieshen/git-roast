package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/Dieshen/git-roast/git"
)

type Roast struct {
	Grade      string // A-F
	Summary    string // One-liner
	Sections   []Section
	Compliment string // One nice thing
}

type Section struct {
	Title    string
	Grade    string
	Comments []string
}

type Provider interface {
	Name() string
	Roast(ctx context.Context, analysis *git.Analysis, severity string) (*Roast, error)
}

// New auto-detects or creates the requested provider
func New(name string, model string) (Provider, error) {
	if name == "" {
		name = detect()
	}

	switch name {
	case "claude":
		return newAnthropic(model), nil
	case "openai":
		return newOpenAI(model), nil
	case "gemini":
		return newGemini(model), nil
	case "openrouter":
		return newOpenRouter(model), nil
	default:
		return nil, fmt.Errorf("unknown provider: %s (supported: claude, openai, gemini, openrouter)", name)
	}
}

// detect picks a provider based on which env var is set
func detect() string {
	keys := []struct {
		env  string
		name string
	}{
		{"ANTHROPIC_API_KEY", "claude"},
		{"OPENAI_API_KEY", "openai"},
		{"GEMINI_API_KEY", "gemini"},
		{"OPENROUTER_API_KEY", "openrouter"},
	}

	for _, k := range keys {
		if os.Getenv(k.env) != "" {
			return k.name
		}
	}
	return ""
}

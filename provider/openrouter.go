package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/Dieshen/git-roast/git"
)

type openrouterProvider struct {
	model string
}

func newOpenRouter(model string) Provider {
	if model == "" {
		model = "meta-llama/llama-4-maverick"
	}
	return &openrouterProvider{model: model}
}

func (o *openrouterProvider) Name() string { return "openrouter" }

func (o *openrouterProvider) Roast(ctx context.Context, analysis *git.Analysis, severity string) (*Roast, error) {
	key := os.Getenv("OPENROUTER_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("OPENROUTER_API_KEY not set")
	}

	prompt := BuildPrompt(analysis, severity)

	body := map[string]any{
		"model": o.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.9,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("HTTP-Referer", "https://github.com/Dieshen/git-roast")
	req.Header.Set("X-Title", "git-roast")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(respBody))
	}

	// Same response shape as OpenAI
	var apiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("parsing API response: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	text := stripCodeFences(apiResp.Choices[0].Message.Content)

	var roast Roast
	if err := json.Unmarshal([]byte(text), &roast); err != nil {
		return nil, fmt.Errorf("parsing roast JSON: %w\nRaw response: %s", err, text)
	}

	return &roast, nil
}

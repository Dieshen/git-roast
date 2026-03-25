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

type anthropicProvider struct {
	model string
}

func newAnthropic(model string) Provider {
	if model == "" {
		model = "claude-sonnet-4-20250514"
	}
	return &anthropicProvider{model: model}
}

func (a *anthropicProvider) Name() string { return "claude" }

func (a *anthropicProvider) Roast(ctx context.Context, analysis *git.Analysis, severity string) (*Roast, error) {
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	prompt := BuildPrompt(analysis, severity)
	
	body := map[string]any{
		"model":      a.model,
		"max_tokens": 2048,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", key)
	req.Header.Set("anthropic-version", "2023-06-01")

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

	// Parse Anthropic response
	var apiResp struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("parsing API response: %w", err)
	}

	if len(apiResp.Content) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	// Parse the JSON roast from the LLM response
	var roast Roast
	if err := json.Unmarshal([]byte(apiResp.Content[0].Text), &roast); err != nil {
		return nil, fmt.Errorf("parsing roast JSON: %w\nRaw response: %s", err, apiResp.Content[0].Text)
	}

	return &roast, nil
}

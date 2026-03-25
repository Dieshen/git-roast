# git-roast

Roast your git history with AI. Multi-provider CLI that analyzes your repo and generates a brutal (or gentle) Developer Report Card.

## Install

```bash
  go install github.com/Dieshen/git-roast@latest
```

## Usage

```bash
  git-roast [flags] [repo-path]
```

## Flags

| Flag       | Short | Default      | Description                        |
| ---------- | ----- | ------------ | ---------------------------------- |
| --provider | -p    | auto-detect  | claude, openai, gemini, openrouter |
| --severity | -s    | normal       | gentle, normal, brutal             |
| --format   | -f    | terminal     | terminal, markdown, json           |
| --model    | -m    | per-provider | Override default model             |
| --version  | -v    |              | Print version                      |

## Environment Variables

Set at least one API key:

```bash
  export ANTHROPIC_API_KEY=sk-...      # Claude
  export OPENAI_API_KEY=sk-...         # GPT-4o
  export GEMINI_API_KEY=AI...          # Gemini
  export OPENROUTER_API_KEY=sk-or-...  # OpenRouter (any model)
```
## Examples

```bash
  # Roast current directory, auto-detect provider
  git-roast

  # Maximum pain
  git-roast -s brutal .

  # Markdown output for sharing
  git-roast -p claude -f markdown ~/my-project > roast.md

  # Use a specific model
  git-roast -p openrouter -m meta-llama/llama-4-maverick .
```

## What Gets Roasted

- Commit Messages — quality, consistency, and shame
- Code Churn — files that can't stop changing
- Stale TODOs — the promises you never kept
- File Sizes — your 5,000-line monsters
- Work-Life Balance — your 3am commit patterns

## License

MIT
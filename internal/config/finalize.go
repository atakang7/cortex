package config

import (
	"fmt"
	"os"
	"strings"
)

// finalize turns the merged file into a Config: defaults filled, indirections
// resolved. Credential resolution is deliberately absent — axon handles it.
func finalize(f file, source string) (Config, error) {
	cfg := Config{
		Name:      f.Name,
		Provider:  f.Provider,
		ModelName: f.Model,
		Source:    source,
	}
	if f.ContextLimit != nil {
		limit := *f.ContextLimit
		if limit < 0 {
			return Config{}, fmt.Errorf("config: context_limit %d is negative — use 0 for no limit, or a token count", limit)
		}
		cfg.ContextLimit = &limit
	}

	if cfg.Name == "" {
		cfg.Name = "cortex"
	}

	if cfg.ModelName == "" {
		return Config{}, ErrNoModel
	}

	if cfg.Provider == "" {
		return Config{}, fmt.Errorf("config: model %q has no provider — set provider: in the config or export LLM_PROVIDER", cfg.ModelName)
	}

	cfg.Pruner = PrunerRef{Provider: f.Pruner.Provider, Model: f.Pruner.Model}
	cfg.Explorer = ExplorerRef{Provider: f.Explorer.Provider, Model: f.Explorer.Model}
	seen := map[string]bool{f.Explorer.Model: true}
	for _, m := range f.Explorer.Models {
		if m = strings.TrimSpace(m); m != "" && !seen[m] {
			seen[m] = true
			cfg.Explorer.Models = append(cfg.Explorer.Models, m)
		}
	}
	if len(f.Pruner.Models) > 0 {
		cfg.Warnings = append(cfg.Warnings, "pruner.models, the free review pool, is retired and ignored: a cheap model no longer decides what leaves the context. Checkpoints are decided by "+orMain(cfg.Pruner.Model)+". Remove pruner.models from your config.")
	}

	prompt, err := resolveSystemPrompt(f.SystemPrompt)
	if err != nil {
		return Config{}, err
	}
	cfg.SystemPrompt = prompt

	for _, srv := range f.MCPServers {
		if srv.Command == "" {
			continue
		}
		cfg.MCPServers = append(cfg.MCPServers, MCPServer{
			Command: srv.Command,
			Args:    srv.Args,
			Env:     srv.Env,
		})
	}

	return cfg, nil
}

func orMain(model string) string {
	if model == "" {
		return "the main model"
	}
	return model
}

// resolveSystemPrompt returns the role text. A value that names a file is
// read from disk, so a long prompt can live in Markdown next to the config
// instead of being folded into a YAML scalar.
func resolveSystemPrompt(v string) (string, error) {
	v = strings.TrimSpace(v)

	if v == "" {
		return DefaultSystemPrompt, nil
	}

	if !looksLikePath(v) {
		return v, nil
	}

	data, err := os.ReadFile(v)
	if err != nil {
		return "", fmt.Errorf("config: read system_prompt %s: %w", v, err)
	}

	return string(data), nil
}

// looksLikePath distinguishes a prompt from a pointer to one. A prompt is
// prose: it has spaces and newlines. A path does not, and ends in a document
// extension or starts with a path separator.
func looksLikePath(v string) bool {
	if strings.ContainsAny(v, " \n\t") {
		return false
	}

	return strings.HasSuffix(v, ".md") ||
		strings.HasSuffix(v, ".txt") ||
		strings.HasPrefix(v, "./") ||
		strings.HasPrefix(v, "../") ||
		strings.HasPrefix(v, "/") ||
		strings.HasPrefix(v, "~/")
}

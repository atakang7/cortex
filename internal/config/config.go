// Package config resolves the one thing cortex must decide before it can
// start: which model to talk to, with what role text, and which MCP servers
// to spawn.
//
// axon owns the runtime — providers, credentials, tool caps, retry policy.
// cortex owns the product — which of those providers to use, the role text
// that makes it a coding agent, and the terminal it talks through.
//
// This package is where that boundary is drawn. It reads cortex's own config,
// then hands the provider and model name to the caller so they can resolve it
// against axon's Settings.
//
// BOUNDARY RULE: config is a leaf. It imports nothing else from this module.
package config

import (
	"errors"
	"os"
	"strings"
)

// Config is the fully resolved answer: every field is final, nothing here
// still needs the environment consulted. Load is the only constructor.
type Config struct {
	// Name labels this agent personality, e.g. "cortex" or "reviewer".
	Name string

	// Provider is the axon provider name, e.g. "openrouter".
	Provider string

	// ModelName is the model within that provider, e.g. "deepseek/deepseek-v3.2".
	ModelName string

	// SystemPrompt is the agent's role text, already read from disk if the
	// config pointed at a file.
	SystemPrompt string

	// MCPServers are subprocesses axon will spawn and harvest tools from.
	MCPServers []MCPServer

	// Pruner names the model that decides checkpoints: which older tool
	// results stay in context. Empty means the main model decides, which is
	// the default and usually the cheapest, since its prompt is cached.
	Pruner PrunerRef

	// Explorer names the cheaper, read-only model behind the explore tool.
	// Empty means no explore tool.
	Explorer ExplorerRef

	// ContextLimit is the estimated input-token ceiling for one request, as
	// cortex.yaml's context_limit set it. Nil means the config said nothing
	// and axon's own model.context_limit decides; a non-nil zero means no
	// ceiling at all.
	//
	// It is a pointer for the same reason axon's is: zero is a meaningful
	// value here, not "unset".
	ContextLimit *int

	// Warnings are notices about the config the user should see, such as a
	// retired setting that is now ignored.
	Warnings []string

	// Source records which file this came from, for the status line. Empty
	// when the built-in defaults were used.
	Source string
}

// MCPServer is one Model Context Protocol subprocess.
type MCPServer struct {
	Command    string
	Args       []string
	Env        []string
	IsolateEnv bool
}

// PrunerRef points at the model that decides checkpoints. An empty Model
// means the main model.
type PrunerRef struct {
	Provider string
	Model    string
}

// ExplorerRef points at the explore tool's models: Model first, then Models
// in turn when one fails. An empty Model means no explore tool.
type ExplorerRef struct {
	Provider string
	Model    string
	Models   []string
}

// ErrNoModel means neither a config file nor the environment named a model.
// The caller turns this into onboarding help rather than a bare failure.
var ErrNoModel = errors.New("config: no model configured")

// Load resolves the configuration.
//
// With an explicit path, that file is the only file consulted and a missing
// one is an error — an operator who names a file means it.
//
// Otherwise two sources are layered, each overriding the last:
//
//  1. the user config at ~/.config/cortex/config.yaml
//  2. the project config at ./cortex.yaml
//
// The environment (LLM_PROVIDER, LLM_MODEL) overrides both, so a one-off
// shell export can switch models without editing anything.
//
// Providers and credentials are not resolved here — they live in axon's
// config. The caller loads axon.Settings separately and calls
// settings.NewClient(cfg.Provider, cfg.ModelName) to build the model.
func Load(explicitPath string) (Config, error) {
	var (
		merged  file
		sources []string
	)

	if explicitPath != "" {
		f, err := readFile(explicitPath)
		if err != nil {
			return Config{}, err
		}
		merged = f
		sources = append(sources, explicitPath)
	} else {
		for _, path := range candidatePaths() {
			f, err := readFile(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return Config{}, err
			}

			overlay(&merged, f)
			sources = append(sources, path)
		}
	}

	applyEnv(&merged)

	return finalize(merged, strings.Join(sources, ", "))
}

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// SaveModel persists a model selection back to the user config file so the
// choice survives restarts. The file is rewritten with yaml.Node so comments
// and field order are preserved; only the top-level provider and model fields
// are touched.
//
// The path is the user config (~/.config/cortex/config.yaml). If it does not
// exist, it is created with just the provider and model, so a session that
// started from environment overrides can still pin a model.
func SaveModel(provider, model string) error {
	path := userConfigPath()
	if path == "" {
		return errors.New("config: cannot locate user config dir")
	}

	var root yaml.Node
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &root); err != nil {
			return fmt.Errorf("config: parse %s: %w", path, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	m := rootMapping(&root)
	setMapField(m, "provider", provider)
	setMapField(m, "model", model)

	out, err := yaml.Marshal(&root)
	if err != nil {
		return fmt.Errorf("config: marshal %s: %w", path, err)
	}

	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("config: mkdir %s: %w", dir, err)
		}
	}

	return os.WriteFile(path, out, 0o644)
}

// SavePruner persists the checkpoint model back to the user config file so
// the choice survives restarts. An empty model clears it: the main model
// decides. The retired free pool (pruner.models) is removed either way.
//
// The path is the user config (~/.config/cortex/config.yaml). If it does not
// exist, it is created with just the pruner block. Comments and field order
// are preserved.
func SavePruner(provider, model string) error {
	return saveRoleModel("pruner", provider, model)
}

// SaveExplorer persists the explore tool's model. An empty model clears it:
// no explore tool.
func SaveExplorer(provider, model string) error {
	return saveRoleModel("explorer", provider, model)
}

func saveRoleModel(key, provider, model string) error {
	path := userConfigPath()
	if path == "" {
		return errors.New("config: cannot locate user config dir")
	}

	var root yaml.Node
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &root); err != nil {
			return fmt.Errorf("config: parse %s: %w", path, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	m := rootMapping(&root)
	node := findOrCreateMap(m, key)
	if key == "pruner" {
		// The retired free review pool goes with any new choice.
		deleteMapField(node, "models")
	}
	if model == "" {
		deleteMapField(node, "provider")
		deleteMapField(node, "model")
	} else {
		setMapField(node, "provider", provider)
		setMapField(node, "model", model)
	}

	out, err := yaml.Marshal(&root)
	if err != nil {
		return fmt.Errorf("config: marshal %s: %w", path, err)
	}

	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("config: mkdir %s: %w", dir, err)
		}
	}

	return os.WriteFile(path, out, 0o644)
}

// SaveContextLimit persists the request budget the editor's slider chose. Zero
// is written as 0, not deleted: "no ceiling" is a real choice, and a config
// that omits the key would silently fall back to axon's default instead.
func SaveContextLimit(tokens int) error {
	if tokens < 0 {
		return fmt.Errorf("config: context_limit %d is negative — use 0 for no limit, or a token count", tokens)
	}

	path := userConfigPath()
	if path == "" {
		return errors.New("config: cannot locate user config dir")
	}

	var root yaml.Node
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &root); err != nil {
			return fmt.Errorf("config: parse %s: %w", path, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	setTypedMapField(rootMapping(&root), "context_limit", "!!int", strconv.Itoa(tokens))

	out, err := yaml.Marshal(&root)
	if err != nil {
		return fmt.Errorf("config: marshal %s: %w", path, err)
	}

	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("config: mkdir %s: %w", dir, err)
		}
	}

	return os.WriteFile(path, out, 0o644)
}

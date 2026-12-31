package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// readFile parses one YAML file. A missing file surfaces as os.ErrNotExist so
// the cascade can skip it while an explicit path can refuse it.
func readFile(path string) (file, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return file{}, err
	}

	var f file
	if err := yaml.Unmarshal(data, &f); err != nil {
		return file{}, fmt.Errorf("config: parse %s: %w", path, err)
	}

	return f, nil
}

// overlay copies every field the higher-priority file actually set onto the
// accumulated result. Absent fields leave the lower layer intact — that is
// what makes a project config able to override only the model name.
func overlay(dst *file, src file) {
	setString(&dst.Name, src.Name)
	setString(&dst.Provider, src.Provider)
	setString(&dst.Model, src.Model)
	setString(&dst.SystemPrompt, src.SystemPrompt)
	if src.ContextLimit != nil {
		limit := *src.ContextLimit
		dst.ContextLimit = &limit
	}
	setString(&dst.Pruner.Provider, src.Pruner.Provider)
	setString(&dst.Pruner.Model, src.Pruner.Model)
	if src.Pruner.Models != nil {
		dst.Pruner.Models = append([]string{}, src.Pruner.Models...)
	}
	setString(&dst.Explorer.Provider, src.Explorer.Provider)
	setString(&dst.Explorer.Model, src.Explorer.Model)
	if src.Explorer.Models != nil {
		dst.Explorer.Models = append([]string{}, src.Explorer.Models...)
	}

	if len(src.MCPServers) > 0 {
		if dst.MCPServers == nil {
			dst.MCPServers = map[string]mcpSrv{}
		}
		for name, srv := range src.MCPServers {
			dst.MCPServers[name] = srv
		}
	}
}

// applyEnv lets the environment win over every file. Only model selection is
// overridable — credentials and endpoints are axon's concern.
func applyEnv(f *file) {
	setString(&f.Provider, os.Getenv("LLM_PROVIDER"))
	setString(&f.Model, os.Getenv("LLM_MODEL"))
}

// setString assigns only when the incoming value carries content, so an
// unset field never blanks out a value a lower layer supplied.
func setString(dst *string, src string) {
	if v := strings.TrimSpace(src); v != "" {
		*dst = v
	}
}

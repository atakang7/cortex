package config

// file mirrors the YAML on disk. Provider and model are plain strings that
// reference entries in axon's config — cortex does not define endpoints or
// carry credentials.
type file struct {
	Name         string            `yaml:"name"`
	Provider     string            `yaml:"provider"`
	Model        string            `yaml:"model"`
	SystemPrompt string            `yaml:"system_prompt"`
	ContextLimit *int              `yaml:"context_limit"`
	Pruner       prunerFile        `yaml:"pruner"`
	Explorer     explorerFile      `yaml:"explorer"`
	MCPServers   map[string]mcpSrv `yaml:"mcp_servers"`
}

type mcpSrv struct {
	Command string   `yaml:"command"`
	Args    []string `yaml:"args"`
	Env     []string `yaml:"env"`
}

type prunerFile struct {
	Provider string `yaml:"provider"`
	Model    string `yaml:"model"`
	// Models configured the free review pool removed in cortex 2.21. It is
	// still read so an old config loads, and reported as ignored.
	Models []string `yaml:"models,omitempty"`
}

type explorerFile struct {
	Provider string `yaml:"provider"`
	Model    string `yaml:"model"`
	// Models are more explorers, tried after Model in turn.
	Models []string `yaml:"models,omitempty"`
}

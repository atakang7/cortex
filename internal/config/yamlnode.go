package config

import (
	"gopkg.in/yaml.v3"
)

// rootMapping resolves the top-level mapping node from a parsed document.
// yaml.Unmarshal into a yaml.Node yields a DocumentNode (Kind==DocumentNode)
// whose first child is the mapping; when the file is empty the node is blank
// and must be created. Callers that mutate fields must operate on this
// mapping, not the document wrapper, or the marshal output is malformed.
func rootMapping(root *yaml.Node) *yaml.Node {
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		m := root.Content[0]
		if m.Kind == yaml.MappingNode {
			return m
		}
	}

	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	if root.Kind == 0 {
		root.Kind = yaml.DocumentNode
	}
	root.Content = []*yaml.Node{m}
	return m
}

// findOrCreateMap returns the mapping node under key in a mapping parent,
// creating it (as a mapping) if absent. If key exists but is not a mapping,
// it is replaced.
func findOrCreateMap(parent *yaml.Node, key string) *yaml.Node {
	if parent.Kind != yaml.MappingNode {
		parent.Kind = yaml.MappingNode
	}

	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			child := parent.Content[i+1]
			if child.Kind != yaml.MappingNode {
				child = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
				parent.Content[i+1] = child
			}
			return child
		}
	}

	child := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	parent.Content = append(parent.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		child,
	)
	return child
}

// setMapField sets a string field in a mapping node, creating or replacing it.
func setMapField(m *yaml.Node, key, value string) {
	setTypedMapField(m, key, "!!str", value)
}

func setTypedMapField(m *yaml.Node, key, tag, value string) {
	if m.Kind != yaml.MappingNode {
		m.Kind = yaml.MappingNode
	}

	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1].Value = value
			m.Content[i+1].Kind = yaml.ScalarNode
			m.Content[i+1].Tag = tag
			return
		}
	}

	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: value},
	)
}

// deleteMapField removes key from a mapping node, if present.
func deleteMapField(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}

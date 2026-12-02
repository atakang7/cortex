// The documentation navigation tree. This is the single source of truth for
// the sidebar, the docs index taxonomy, and the prev/next pager.
export const nav = [
  {
    label: 'Getting started',
    pages: [
      { slug: 'getting-started/install', title: 'Install' },
      { slug: 'getting-started/quick-start', title: 'Quick start' },
    ],
  },
  {
    label: 'Guides',
    pages: [
      { slug: 'guides/configuration', title: 'Configuration' },
      { slug: 'guides/interactive', title: 'Interactive mode' },
      { slug: 'guides/non-interactive', title: 'Non-interactive mode' },
      { slug: 'guides/commands', title: 'Slash commands' },
      { slug: 'guides/keyboard', title: 'Keyboard reference' },
    ],
  },
  {
    label: 'Concepts',
    pages: [
      { slug: 'concepts/architecture', title: 'Architecture' },
      { slug: 'concepts/pruner', title: 'The pruner' },
      { slug: 'concepts/trace-log', title: 'Trace log' },
      { slug: 'concepts/mcp-servers', title: 'MCP servers' },
    ],
  },
  {
    label: 'Playground',
    pages: [
      { slug: 'playground/overview', title: 'Overview' },
      { slug: 'playground/running-tasks', title: 'Running tasks' },
      { slug: 'playground/reading-traces', title: 'Reading traces' },
      { slug: 'playground/tasks', title: 'Tasks reference' },
    ],
  },
  {
    label: 'Reference',
    pages: [
      { slug: 'reference/cli', title: 'CLI' },
      { slug: 'reference/config-file', title: 'Config file' },
      { slug: 'reference/api-keys', title: 'API keys' },
    ],
  },
  {
    label: 'Runtime',
    pages: [
      { slug: 'runtime', title: 'Axon runtime' },
      { slug: 'runtime/start/quickstart', title: 'Library quick start' },
      { slug: 'runtime/start/overview', title: 'Runtime overview' },
      { slug: 'runtime/concepts/turn-loop', title: 'Turn loop' },
      { slug: 'runtime/concepts/context', title: 'Context management' },
      { slug: 'runtime/concepts/sessions', title: 'Sessions and memory' },
      { slug: 'runtime/concepts/events', title: 'Events' },
      { slug: 'runtime/tools/builtins', title: 'Built-in tools' },
      { slug: 'runtime/tools/custom', title: 'Custom tools' },
      { slug: 'runtime/tools/mcp', title: 'Runtime MCP servers' },
      { slug: 'runtime/configuration/setup', title: 'Runtime setup' },
      { slug: 'runtime/configuration/yaml', title: 'Runtime policies' },
      { slug: 'runtime/configuration/locations', title: 'Runtime file locations' },
      { slug: 'runtime/internals/architecture', title: 'Runtime architecture' },
      { slug: 'runtime/internals/security', title: 'Security boundaries' },
      { slug: 'runtime/internals/retries', title: 'Retries' },
    ],
  },
];

// Flatten into a single ordered list for prev/next paging.
export const flat = nav.flatMap((sec) => sec.pages);

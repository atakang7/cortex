# Cortex for VS Code

The extension launches `cortex -stdio` and renders the CLI's session history, tool events, answers and context state. It lets you resume saved sessions, open a new chat and switch provider or model from the editor.

[Install and test Cortex](https://github.com/atakang7/cortex#vs-code)

Open the command palette to use **Cortex: Focus**, **Cortex: Ask**, **Cortex: Stop** and **Cortex: New Chat**. Use **Cortex: Open Trace**, **Cortex: Open Session**, **Cortex: Open Config** and **Cortex: Open TUI** to inspect a session or continue from the terminal.

The mentor bridge ships with the extension. In a source checkout, reference `extension/mentor-bridge.cjs` from the repository root when configuring it as an MCP server.

[Runtime protocol](docs/CORTEX-RUNTIME.md) · [CLI integration](docs/CORTEX-INTEGRATION.md) · [Product specification](docs/CORTEX-PRODUCT-SPEC.md)

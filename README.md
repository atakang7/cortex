# ◆ Cortex

Cortex is a terminal coding agent and VS Code extension built on the Axon Go runtime. Both clients use the same tools, model configuration and persistent sessions.

[![CI](https://github.com/atakang7/cortex/actions/workflows/ci.yml/badge.svg)](https://github.com/atakang7/cortex/actions/workflows/ci.yml)
[![MIT license](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[Documentation](https://atakang7.github.io/cortex/docs/) · [Releases](https://github.com/atakang7/cortex/releases) · [Go API](https://pkg.go.dev/github.com/atakang7/cortex/v2/runtime)

| Path | Contents |
| --- | --- |
| [cmd/](cmd/) | Cortex CLI, VS Code JSON bridge and Agent Client Protocol server |
| [runtime/](runtime/) | Axon runtime library, tools, sessions, model clients and example runtime settings |
| [extension/](extension/) | VS Code extension, webview, mentor bridge and local installers |
| [scripts/](scripts/) | CLI installer and evaluation harness |
| [internal/](internal/) | CLI configuration and terminal UI |
| [docs/](docs/) | Documentation site |

## Install

On Linux and macOS, run the CLI installer from the checkout.

```sh
sh scripts/install.sh
cortex --version
```

[GitHub Releases](https://github.com/atakang7/cortex/releases) also has archives for Linux and macOS on AMD64 and ARM64, and Windows on AMD64. Extract the binary into a directory on your PATH. On Windows the shell tools prefer Git Bash and fall back to PowerShell. Windows Job Objects handle process-tree termination.

With Go 1.26.2 or newer, you can install the CLI from the module.

```sh
go install github.com/atakang7/cortex/v2/cmd/cortex@latest
cortex --version
```

The binary goes to `GOBIN` or `GOPATH/bin`. Release builds include the version, commit and build date. Source builds report `dev` unless built with release metadata.

### VS Code

Install the CLI on the editor host and put it on PATH, or set `cortex.executablePath` in VS Code. With a release VSIX, run `code --install-extension cortex-agent.vsix`. See the [extension documentation](extension/) for commands and the protocol.

To build and install the extension from source, use Node.js 22 or newer and run the installer from the repository root. It packages the extension, installs it, verifies its version and runtime file hashes, and enables pre-push verification.

```sh
./extension/install.sh
```

```powershell
.\extension\install.ps1
```

The Windows installer updates local VS Code and detected WSL servers by default. Use `-Target local` or `-Target wsl -Distro Ubuntu` to select a target. Use `-Code` with a nonstandard Windows installation. After the installer completes, run **Developer: Reload Window** in VS Code.

## Build and test

From the repository root, with Go 1.26.2 or newer.

```sh
go build ./...
go build -o bin/cortex ./cmd/cortex
go vet ./...
go test ./...
```

Use `bin/cortex.exe` as the output path on Windows. For the extension, use the pnpm version declared in [extension/package.json](extension/package.json).

```sh
cd extension
pnpm install --frozen-lockfile
pnpm run lint
pnpm test
pnpm exec playwright install chromium
pnpm test:ui
pnpm run package
```

The VSIX is written to `extension/dist/`. Run `pnpm run check:installed` in `extension/` to recheck the local installation receipt. Reinstall after changing a packaged runtime file.

Run `npm ci && npm run build` in `docs/` to build the documentation site.

## Quick start

Set the provider and model in `~/.config/cortex/config.yaml`, or put `cortex.yaml` in the working directory to override those choices for one project.

```yaml
provider: openrouter
model: deepseek/deepseek-v3.2
```

`LLM_PROVIDER` and `LLM_MODEL` override the selected provider and model. After configuring the runtime below, run `cortex` for the terminal UI or `cortex -prompt "Summarize this repository"` for a one-shot request. The CLI sends the final answer to stdout and progress to stderr in one-shot mode.

[CLI flags](https://atakang7.github.io/cortex/docs/reference/cli/) · [Slash commands](https://atakang7.github.io/cortex/docs/guides/commands/) · [CLI configuration](https://atakang7.github.io/cortex/docs/guides/configuration/)

## Runtime configuration

Copy [runtime/axon.example.yaml](runtime/axon.example.yaml) to `~/.config/axon/axon.yaml`. Put provider credentials in `~/.config/axon/.env` as `NAME=value` entries. The runtime resolves `${VAR}` references in the settings from that file. When `XDG_CONFIG_HOME` is set, both default paths are under its `axon/` directory. `AXON_CONFIG` and `AXON_ENV` override the paths individually.

Runtime settings define providers, retries, tools and context policy. CLI settings choose the model, prompt and MCP servers for the coding agent. Existing settings and session locations carry over to the combined checkout.

[Runtime policies](https://atakang7.github.io/cortex/docs/runtime/configuration/yaml/) · [File locations](https://atakang7.github.io/cortex/docs/runtime/configuration/locations/)

## Embed the runtime

```sh
go get github.com/atakang7/cortex/v2/runtime
```

Import `github.com/atakang7/cortex/v2/runtime` as `axon`. Construct a model client and pass it to `axon.New` with your system prompt and event callback. Call `Agent.Step` to run a turn and `Agent.Close` to close tools and background processes.

[Library quick start](https://atakang7.github.io/cortex/docs/runtime/start/quickstart/) · [Architecture](https://atakang7.github.io/cortex/docs/runtime/internals/architecture/) · [Working context](runtime/WORKING_CONTEXT.md)

## Playground

The [evaluation harness](scripts/eval/) copies tasks into temporary repositories, runs a Cortex binary and grades the results. Go tasks materialize their module manifests inside the temporary repositories. See [running tasks](https://atakang7.github.io/cortex/docs/playground/running-tasks/) and [reading traces](https://atakang7.github.io/cortex/docs/playground/reading-traces/).

[Contributing](CONTRIBUTING.md) · [MIT license](LICENSE)

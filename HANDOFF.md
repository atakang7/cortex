# Handoff: Cortex pruner + planning

Work lives in `C:/Users/atakan/Documents/Codex/2026-10-24/dostum-bizim-axon-cortex-vard-ya/work/` (go.work with `axon/` and `cortex/`; Go toolchain at `work/go/bin`). Run tests with `env -u OPENROUTER_API_KEY go test ./...` (one load test fails when the key is set). The extension is `work/vscode-cortex` in this (2026-10-23) folder; Node/pnpm are not on PATH — use the Codex runtime at `C:\Users\atakan\.cache\codex-runtimes\codex-primary-runtime\dependencies\node` (`node_modules/pnpm/bin/pnpm.cjs`).

## Goal contract (2026-10-25, latest)
- **axon `v2.5.0`**: goals as the conversation's source of truth (`axon/GOALS.md`). `goal` tool records criteria (oracle command, expect, baseline block + quote, user-word constraints); status is computed from the log (latest matching oracle run decides, any later write → stale); goal block at the end of every request; first edit without criteria gets a note; turn ending unproven gets one note, a second only if failed/stale. Fixes: `withNudge` silently dropped every note when a trailing system block existed; quotes tolerate the read line-number gutter.
- **cortex `v2.18.0`**: prompt rewritten around explore → distill (record criteria before changing) → perform → re-run oracles; Windows prompt now names the real exec shell (Git Bash if installed — it always said PowerShell); bridge state carries `goal`.
- **vscode-cortex `1.5.0`**: goal bar above the composer with per-criterion state; "turn ended with the goal unproven" shown as an error.
- Live runs (GLM, temp dir): the net works (agent ended with K1 met by its oracle instead of an unproven "done"). Model gaps still seen: it records criteria after editing (despite the early note), skips exploring for an existing test, and partly repeats its answer after a note.

## Goal tree + enricher (2026-10-24)
- **axon `v2.4.0`**: goal tree derived from the log (session > runs > task steps > blocks); fast enricher (every ~3K tokens, one free model, syntax keep/lines/match/head/tail/note, validated per block); finished steps fold to step cards (newest kept); reviewer baseline reset after reductions (was stuck at the pre-fold size). Design and thought experiments: `axon/WORKING_CONTEXT.md`. Live check with nemotron free: 54.8 KB → 16.7 KB on 14 real blocks.
- **cortex `v2.17.0`** (new operating-loop prompt from v2.16 + trim/step-card guidance), **vscode-cortex `1.4.0`**; all installed on Windows and WSL.
- To watch: enricher latency (free model took 2.5 min once; timeout 3 min), note quality, whether agents advance the task plan often enough for steps to fold.

## Working context (2026-10-24)
- **axon `v2.3.0`**: run folding, stale stubs, budget governor that never stalls, background run notes. Design: `axon/WORKING_CONTEXT.md`. Replay on the stuck android sessions: 218K → 14K and 530K → 20K tokens, no model call.
- **cortex `v2.15.0`** (uses axon v2.3.0) installed on Windows and WSL. **vscode-cortex `1.3.1`** shows run folding as a pruning activity; installed and hash-verified on both.
- To watch: card quality in long sessions, how often run notes are rejected as ungrounded, whether `keep_runs` (moderate = 3) feels right.

## Shipped earlier (2026-10-24)
Single developer: changes go straight to `main`; pushing `main` runs semantic-release.
- **axon `v2.2.0`** (main `299e7bb`): whole-context category pruner, calibrated token budget, plan-then-batch gathering, `PruneInfo.Before` measured with the post-pass meter ratio.
- **cortex `v2.14.0`** (main `f60cb51`): uses axon v2.2.0; `--stdio` bridge state now has `pruner_models` (the free review pool).
- **vscode-cortex `1.3.0`** (main `0859c15`): background category reviews / input-budget compaction show as pruning activities (closed on prune_end, failure, discard or turn end); runtime notices (batch nudge, model route) are listed; pruner control shows the free pool and offers only `:free` models; multi-file reads summarized.

Installed: cortex 2.14.0 at `C:\Users\atakan\.local\bin\cortex.exe` and WSL `~/.local/bin/cortex` (backups `*.before-*`); extension 1.3.0 in Windows VS Code and the WSL VS Code server (hash-verified by `install.ps1`). WSL config gained the `pruner.models` pool (backup `config.yaml.before-whole-context-*`).

Backups of superseded local work: extension repo `git stash list` ("backup before sync to origin/main"); old cortex bridge draft at `outputs/old-checkout-editor-bridge-draft.patch`.

## Done earlier
1. **Token budget** (`axon/token_meter.go`, `context_budget.go`): estimates calibrated per model from provider `prompt_tokens`. Main agent limit 70K; curator requests have `InputLimit = 200K` so the whole context is reviewed in ONE request.
2. **Pruner robustness** (`pruner_categories.go`, `pruner_fallback.go`): first-output timeout for free models; one flawed category no longer voids the review; reviewers that omit candidates are asked to complete.
3. **Plan-then-gather** (`axon/gather.go`, `loop.go`, `tool_read.go`, `cortex/internal/config/prompt.go`): `read` accepts `files:[...]`; consecutive read/search calls run in parallel; nudge after 2 single-lookup rounds.

## To do
1. Watch a real session in VS Code: does the agent batch reads? Is the nudge too frequent? Do reviewers park sensibly? (All three are now visible in the activity list.)
2. `docs/CORTEX-INTEGRATION.md` in the extension still describes the pre-bridge `-prompt` subprocess mode.

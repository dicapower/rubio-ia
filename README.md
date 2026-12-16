<p align="center">
  <img src="assets/logo.svg" alt="Rubio-IA logo" width="140">
</p>

# Rubio-IA

A short working agreement for your coding agent, in about 490 tokens.

Rubio-IA writes one small block into the global instructions of Claude Code, Cursor, Codex CLI, OpenCode and Gemini CLI: be direct, verify before claiming, size the work, never touch secrets, and use [noah](https://github.com/dicapower/noah) for memory when it is installed. It has no persona and no tone of its own. For large or risky changes it adds one skill, `sdd-plan`: plan, approve, build, verify.

Go, standard library only. No network, no telemetry, no cgo. Apache-2.0, DICA POWER OÜ. [Español](README.es.md)

## noah and Rubio-IA: what they are and how they fit

Two small tools with different jobs. They work best together, and each works alone.

| | noah | Rubio-IA |
|---|---|---|
| What it is | A memory: a notebook on your computer that your agent saves to and searches | A working agreement: a short block in your agent's instructions |
| It answers | "What did we decide last week?" | "How should I work here, and when do I use my memory?" |
| Without the other | Works. The agent saves when it thinks of it | Works. Its memory rules are ignored and plans go to `docs/plans/` |

```mermaid
flowchart LR
  R["Rubio-IA<br/>how to work<br/>~490 tokens"] -->|rules| A["Your agent<br/>Claude Code, Cursor, Codex, OpenCode or Gemini"]
  A <-->|save and search| N["noah<br/>what to remember<br/>local SQLite file"]
```

Rubio-IA tells the agent when to look things up and what is worth saving; noah keeps it between sessions. Neither edits the other's files, and neither uses the network.

## Quick start (about 3 minutes)

**1. Install both.** macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/dicapower/noah/main/install.sh | sh
curl -fsSL https://raw.githubusercontent.com/dicapower/rubio-ia/main/install.sh | sh
```

Windows (PowerShell, no admin needed):

```powershell
irm https://raw.githubusercontent.com/dicapower/noah/main/install.ps1 | iex
irm https://raw.githubusercontent.com/dicapower/rubio-ia/main/install.ps1 | iex
```

**2. Connect noah to your agent.** Claude Code: `claude mcp add noah --scope user -- noah mcp`. Cursor, Codex, OpenCode, Gemini CLI, Windsurf, Copilot: run `noah setup <agent>` and follow what it prints (it never edits your configuration).

**3. Add the working agreement.** `rubio setup` (answers in the language you write in) or `rubio setup --lang es-ES` for Spanish from Spain.

Open a new terminal if a command is not found, restart your agent, and check with `noah doctor` and `rubio doctor`. Then just work: *"remember that we use Firebase Auth for login"*. Changing your mind is safe: `rubio remove` takes the agreement out, and every change is backed up first (`rubio restore`).

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/dicapower/rubio-ia/main/install.sh | sh
```

Homebrew:

```sh
brew tap dicapower/rubio-ia https://github.com/dicapower/rubio-ia
brew install dicapower/rubio-ia/rubio
```

Windows without Scoop (PowerShell):

```powershell
irm https://raw.githubusercontent.com/dicapower/rubio-ia/main/install.ps1 | iex
```

Scoop (Windows):

```sh
scoop bucket add rubio https://github.com/dicapower/rubio-ia
scoop install rubio
```

Or download a release archive; checksums are in `SHA256SUMS`.

## Update

Two steps, the same on every system:

1. Install the new version the way you installed the first one: run the `install.sh` line again, or `brew upgrade rubio`, or `scoop update rubio`. Rubio-IA never updates itself and never goes online.
2. Run `rubio setup`, then restart your agent. It keeps the language you chose, backs up what it changes and says "already up to date" when there is nothing to do.

Not sure whether you are current? `rubio doctor` compares what is installed in your agent with what your `rubio` would write, and tells you to run `rubio setup` if they differ. New phase commands and changes to the agreement only reach your agent in step 2.

## Use

```sh
rubio setup --lang es-ES      # auto (default), es-ES or en
rubio doctor                  # what is installed, what competes with it, and what your agent loads on every request
rubio setup --dry-run         # show the changes without making them
rubio remove                  # take Rubio-IA out again
rubio restore --list          # every change is backed up first
rubio restore [ID]            # undo the last change, or the one you name
```

Restart your agent after `setup` so it reloads its instructions.

## What it writes

| Where | What |
|---|---|
| `~/.claude/CLAUDE.md` | the core, inside `<!-- rubio-ia:core -->` markers; your own text is never touched |
| `~/.cursor/rules/rubio-ia.mdc` | the same core as an always-on rule |
| `~/.claude/skills/sdd-*/`, `~/.cursor/skills/sdd-*/`, `~/.agents/skills/sdd-*/` (Codex), `~/.config/opencode/skills/sdd-*/`, `~/.gemini/skills/sdd-*/` | the planning skill and its five phase commands (skip them with `--no-skills`) |
| `~/.rubio-ia/backups/` | the files `rubio` touched, the last ten changes |

A skill with the same name that you wrote yourself is never overwritten or removed.

## sdd-plan

Small changes are just done. Medium ones get a plan of at most five lines. Large or risky ones follow explore, propose (you approve before anything is built), spec and tasks, apply, verify. High-risk changes get an independent review with a findings list and at most one correction round. Notes go to noah when available, otherwise to `docs/plans/<change>.md`.

### Phase commands

To run one phase at a time, type the command with the name of the change:

| Command | Phase | Saved in noah as |
|---|---|---|
| `/sdd-explore <change>` | read the code, no edits | `sdd/<change>/explore` |
| `/sdd-propose <change>` | goal, scope, approach, risks; waits for your approval | `sdd/<change>/propose` |
| `/sdd-spec <change>` | acceptance criteria and ordered tasks | `sdd/<change>/spec` |
| `/sdd-apply <change>` | do the tasks, tick each one | `sdd/<change>/spec` |
| `/sdd-verify <change>` | check the criteria with evidence, close | `sdd/<change>/verify`, `sdd/<change>/summary` |

Each command does its phase and stops, then names the next one. They are hidden from the model, so they cost no context in sessions that do not use them; `sdd-plan` stays visible so the agent can pick it for large changes.

## Coming from Gentle-AI

```sh
rubio doctor
rubio migrate gentle-ai            # prints the plan, changes nothing
rubio migrate gentle-ai --yes      # applies it, with a backup
```

It removes the Gentle-AI blocks from `CLAUDE.md`, unsets the Gentleman output style and deletes its Cursor rule. Add `--skills` to also remove the `sdd-*` skills, agents and commands, and `--plugins` to disable the Engram plugin. Rubio-IA's own `sdd-*` skills are recognised by their marker and stay. Your other skills stay. If Gentle-AI's `sdd-*` skills were in the way, `setup` told you it skipped them: after migrating, run `rubio setup` again. `~/.gentle-ai` is not touched; if it holds old backups (they can be gigabytes and include chat history), `doctor` tells you their size and you decide.

## Limits

- Five agents today: Claude Code, Cursor, Codex CLI, OpenCode and Gemini CLI (the core goes in `~/.codex/AGENTS.md`, `~/.config/opencode/AGENTS.md` and `~/.gemini/GEMINI.md`). Windsurf and Copilot are not supported yet.
- It cannot make an agent obey. It makes the instructions short enough to be read.
- Memory needs [noah](https://github.com/dicapower/noah); without it that section is ignored. If a memory tool fails or is denied, the agreement tells the agent to say so once and keep working: memory never blocks the task.
- `rubio doctor` prints, for each agent, an estimate of what is loaded on every request: the whole instructions file plus the name and description of every installed skill (not their bodies), and names the three biggest skills when they add up to more than 1,000 tokens. It cannot see MCP tool definitions, plugins or the agent's own prompt, so the real total is higher. The estimate is four bytes per token; real tokenizers differ by tens of percent.

## Contributing

Rubio-IA is maintained by one person and does not accept pull requests or outside contributions. Bug reports and questions are welcome as [issues](https://github.com/dicapower/rubio-ia/issues). The code is Apache-2.0, so you are free to fork it.

## Brand

Logos, the shared social preview and the colour palette are described in [assets/BRAND.md](assets/BRAND.md).

## Development

```sh
go vet ./... && go test ./...
```

A test keeps the core under 1,000 tokens and checks that it only names noah tools that exist.

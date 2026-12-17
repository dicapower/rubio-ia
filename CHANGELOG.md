# Changelog

## Unreleased

- `rubio setup -h` and `rubio remove -h` now print the usage and exit 0. Before, they printed only "error: flag: help requested" and exited 1.
- The agreement now says that when a memory tool fails or is denied, the agent reports it once and carries on: memory never blocks the task. The core grows by about 30 tokens (now about 490 in the largest language, still under the 1,000 cap). Run `rubio setup` to receive it; `rubio doctor` reports older installs as out of date.
- `rubio doctor` shows what each agent loads on every request (instructions file plus skill names and descriptions), warns above 6,000 tokens, and names the biggest skills. It is an estimate and leaves out MCP tools, plugins and the agent's own prompt.
- `rubio setup` and `rubio remove` now also work with Codex CLI (`~/.codex/AGENTS.md`, skills in `~/.agents/skills`), OpenCode (`~/.config/opencode/AGENTS.md` and `skills`) and Gemini CLI (`~/.gemini/GEMINI.md` and `skills`), besides Claude Code and Cursor. Same rules: backup first, only the marker block and skills with the Rubio-IA marker are touched. Without `--agent`, every one of them found on the machine is configured.

## v0.3.0 — 2026-12-02

- The commands are now `/sdd-explore`, `/sdd-propose`, `/sdd-spec`, `/sdd-apply` and `/sdd-verify`, plus the `sdd-plan` skill for the whole flow. They replace `/rubio-*` and `rubio-plan`. Notes in noah go under `sdd/<change>/<phase>` instead of `plan/<change>/<phase>`; the skill points at the old topic for work started with 0.2.
- `rubio setup` removes the skills it installed under the old `rubio-*` names (only those with its marker; a skill of yours with such a name is left alone) and backs them up, so `restore` brings them back. `rubio remove` takes out both generations. `rubio doctor` reports the old names as out of date.
- `rubio migrate gentle-ai --skills` no longer removes Rubio-IA's own `sdd-*` skills: it recognises them by their ownership marker and removes only Gentle-AI's. Before this change the glob would have deleted both.
- `rubio setup` lists skills in a fixed order.

## v0.2.0 — 2026-12-02

- Updating is two steps and documented (README, "Update"): install the new binary, then `rubio setup`.
- `rubio setup` without `--lang` keeps the language already installed instead of resetting it to `auto`. Before, updating could silently change the language you had chosen.
- `rubio doctor` warns when the instructions or skills installed in your agent are older than your `rubio` and says to run `rubio setup`. Someone who installed with `--no-skills`, or edited the block by hand, is not nagged.
- The messages at the end of `install.sh` and `install.ps1` now say the same thing for a first install and for an update.
- Phase commands for `rubio-plan`: `/rubio-explore`, `/rubio-propose`, `/rubio-spec`, `/rubio-apply` and `/rubio-verify`, each taking the name of the change and saving to noah under `plan/<change>/<phase>`. They are hidden from the model (`disable-model-invocation`), so they add nothing to the context of other sessions. A test enforces that.
- Issue templates (bug report, question); blank issues are off and security reports are pointed to `SECURITY.md`.
- `SECURITY.md` (how to report a vulnerability, scope, supported versions). The README says that outside contributions are not accepted.
- Logos of Rubio (Rubio-IA) and Noah (noah), plus the shared social preview image and Roma. See `assets/BRAND.md`.

## v0.1.1

- `migrate` no longer suggests `--plugins` when you already passed it.
- Line endings are forced to LF, so embedded assets match on Windows checkouts.
- The release workflow fetches checksums with `gh`, so packaging works in any repository.
- READMEs now explain how Rubio-IA works with noah.

## v0.1.0

First release.

- `rubio setup` writes a short working agreement (about 470 tokens) into Claude Code (`~/.claude/CLAUDE.md`) and Cursor (`~/.cursor/rules/rubio-ia.mdc`), inside a marked block that never touches your own text.
- Language rule: `auto` (answer in the language you write in), `es-ES` (Spanish from Spain) or `en`.
- `rubio-plan` skill: plan, approve, build, verify for large or risky changes, with an independent review for high-risk ones.
- `rubio remove`, `rubio restore` and `rubio doctor`. Every change is backed up first; the ten latest backups are kept.
- `rubio migrate gentle-ai`: removes Gentle-AI's blocks, output style and rule file. It prints a plan and changes nothing until you pass `--yes`.
- No network access, no telemetry, no cgo. Installs with `install.sh`, Homebrew or Scoop.

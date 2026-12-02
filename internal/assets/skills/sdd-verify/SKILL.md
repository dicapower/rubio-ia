---
name: sdd-verify
description: Phase 5 of sdd-plan. Check every acceptance criterion with evidence, report findings by severity and close the change.
disable-model-invocation: true
argument-hint: <change>
---
<!-- rubio-ia:skill -->

Change: $ARGUMENTS (a short slug such as `add-billing-export`; if it is empty, ask for it, one question).

This is one phase of `sdd-plan`. Run only this phase, then stop.

Notes go to noah with `mem_save` when its tools are available; otherwise to a section of `docs/plans/<change>.md`. The same topic revises a note, so a phase can be redone.

1. `mem_get` the note `sdd/<change>/spec`.
2. Check every acceptance criterion with evidence: command output and test names, not impressions.
3. Report findings as CRITICAL (blocks), WARNING (real risk) or SUGGESTION (optional). Never mark done with an open CRITICAL.
4. For security, data, money or irreversible changes, do the independent review described in `sdd-plan`.
5. Save the result under topic `sdd/<change>/verify`. When nothing blocks, also save `sdd/<change>/summary`: decision, what changed, how it was verified and what is left open.

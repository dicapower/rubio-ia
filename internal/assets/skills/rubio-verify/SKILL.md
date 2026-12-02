---
name: rubio-verify
description: Phase 5 of rubio-plan. Check every acceptance criterion with evidence, report findings by severity and close the change.
disable-model-invocation: true
argument-hint: <change>
---
<!-- rubio-ia:skill -->

Change: $ARGUMENTS (a short slug such as `add-billing-export`; if it is empty, ask for it, one question).

This is one phase of `rubio-plan`. Run only this phase, then stop.

Notes go to noah with `mem_save` when its tools are available; otherwise to a section of `docs/plans/<change>.md`. The same topic revises a note, so a phase can be redone.

1. `mem_get` the note `plan/<change>/spec`.
2. Check every acceptance criterion with evidence: command output and test names, not impressions.
3. Report findings as CRITICAL (blocks), WARNING (real risk) or SUGGESTION (optional). Never mark done with an open CRITICAL.
4. For security, data, money or irreversible changes, do the independent review described in `rubio-plan`.
5. Save the result under topic `plan/<change>/verify`. When nothing blocks, also save `plan/<change>/summary`: decision, what changed, how it was verified and what is left open.

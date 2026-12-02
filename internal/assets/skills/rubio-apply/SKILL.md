---
name: rubio-apply
description: Phase 4 of rubio-plan. Do the tasks of a spec in order and tick each one when its check passes.
disable-model-invocation: true
argument-hint: <change>
---
<!-- rubio-ia:skill -->

Change: $ARGUMENTS (a short slug such as `add-billing-export`; if it is empty, ask for it, one question).

This is one phase of `rubio-plan`. Run only this phase, then stop.

Notes go to noah with `mem_save` when its tools are available; otherwise to a section of `docs/plans/<change>.md`. The same topic revises a note, so a phase can be redone.

1. `mem_get` the note `plan/<change>/spec`.
2. Do the tasks in order. Tick each one only when its check passes, and save the ticked list under the same topic.
3. If reality differs from the plan, stop, update the plan, and tell the user what changed and why before going on.
4. Stop when all tasks are ticked. Next: `/rubio-verify <change>`.

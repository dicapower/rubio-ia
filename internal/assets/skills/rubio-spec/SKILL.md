---
name: rubio-spec
description: Phase 3 of rubio-plan. Turn an approved proposal into checkable acceptance criteria and ordered tasks.
disable-model-invocation: true
argument-hint: <change>
---
<!-- rubio-ia:skill -->

Change: $ARGUMENTS (a short slug such as `add-billing-export`; if it is empty, ask for it, one question).

This is one phase of `rubio-plan`. Run only this phase, then stop.

Notes go to noah with `mem_save` when its tools are available; otherwise to a section of `docs/plans/<change>.md`. The same topic revises a note, so a phase can be redone.

1. `mem_get` the note `plan/<change>/propose` and confirm the user approved it. If not, ask.
2. Write the acceptance criteria as statements a test or a command can check.
3. Write the tasks in order, each small enough to verify on its own.
4. Save both under topic `plan/<change>/spec`.
5. Stop. Next: `/rubio-apply <change>`.

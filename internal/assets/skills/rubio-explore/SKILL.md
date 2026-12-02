---
name: rubio-explore
description: Phase 1 of rubio-plan. Read the code behind a change and record what exists, what constrains it and what is unknown. No edits.
disable-model-invocation: true
argument-hint: <change>
---
<!-- rubio-ia:skill -->

Change: $ARGUMENTS (a short slug such as `add-billing-export`; if it is empty, ask for it, one question).

This is one phase of `rubio-plan`. Run only this phase, then stop.

Notes go to noah with `mem_save` when its tools are available; otherwise to a section of `docs/plans/<change>.md`. The same topic revises a note, so a phase can be redone.

1. `mem_search` for `plan/<change>`. If earlier phases exist, `mem_get` them and say where the work stands.
2. Read the code that matters. Edit nothing.
3. Write what exists, what constrains the change and what is unknown.
4. Save it under topic `plan/<change>/explore`.
5. Stop. Next: `/rubio-propose <change>`.

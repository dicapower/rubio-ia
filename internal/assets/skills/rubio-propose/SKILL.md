---
name: rubio-propose
description: Phase 2 of rubio-plan. Propose goal, scope, approach and risks for a change, then wait for approval.
disable-model-invocation: true
argument-hint: <change>
---
<!-- rubio-ia:skill -->

Change: $ARGUMENTS (a short slug such as `add-billing-export`; if it is empty, ask for it, one question).

This is one phase of `rubio-plan`. Run only this phase, then stop.

Notes go to noah with `mem_save` when its tools are available; otherwise to a section of `docs/plans/<change>.md`. The same topic revises a note, so a phase can be redone.

1. `mem_get` the note `plan/<change>/explore`. If it is missing, run the explore phase first.
2. Write the goal, the scope, what is out of scope, the chosen approach with one rejected alternative and why, and the risks. Include the design here.
3. Save it under topic `plan/<change>/propose`.
4. **Stop and wait for the user's approval.** Build nothing before it. Next: `/rubio-spec <change>`.

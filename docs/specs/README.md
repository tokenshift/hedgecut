# Specs

Feature specifications for Hedgecut, one folder per feature: `NNNN-<slug>/`. Ideas not yet specced are listed in the [roadmap](../ROADMAP.md).

- `spec.md`: **what** and **why**. Problem, user stories, acceptance criteria. No implementation. Template: [spec-template.md](spec-template.md).
- `plan.md`: **how**. Approach, affected code, tests, and the ADRs it relies on. Template: [plan-template.md](plan-template.md).

## Workflow

1. `spec-create`: draft `spec.md` (status `Draft`). Unknowns are marked `[NEEDS CLARIFICATION: ...]`.
2. `spec-clarify`: resolve the markers with a human. When none remain, status becomes `Ready`.
3. `spec-plan`: write `plan.md` for a `Ready` spec. Architectural decisions go to new ADRs (`adr-create`), not into the plan.
4. `spec-implement`: build what `plan.md` describes, with a test for every acceptance criterion and all required checks passing. When the acceptance criteria pass, the spec's status becomes `Done`.

Specs and plans are living documents until `Done`; edit them as understanding changes. Decisions that outlive a feature belong in [ADRs](../decisions/), and project-wide rules in [CONSTITUTION.md](../../CONSTITUTION.md).

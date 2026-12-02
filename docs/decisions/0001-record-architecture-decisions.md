# 0001. Record architecture decisions

- **Status:** Accepted (2026-12-02)

## Context

Hedgecut will accumulate architectural decisions (language, storage, concurrency, interfaces, dependencies, etc.) made by both humans and AI agents. Without a record, the reasoning behind them is lost, gets re-litigated, or must be re-derived from code and chat history.

## Decision

We will record architecture decisions as Architecture Decision Records (ADRs), one Markdown file per decision, in `docs/decisions/`.

- **Format:** Michael Nygard's template (Title, Status, Context, Decision, Consequences), extended with an optional *Considered options* section from MADR, for contested decisions, and an append-only *Retrospective* section following Joel Parker Henderson's ADR guidance. See [`NNNN-template.md`](NNNN-template.md).
- **Filenames:** `NNNN-kebab-case-title.md`, where `NNNN` is the ADR's 4-digit, zero-padded number, assigned sequentially when the ADR is proposed.
- **Status values:**
  - `Proposed`: under discussion; may be edited freely.
  - `Accepted (date)`: approved and binding.
  - `Amended (date)`: accepted, then revised in place because some embedded decisions or direction changed while the core decision still holds; binding. The Retrospective records each amendment.
  - `Rejected (date)`: a proposal that was never accepted.
  - `Superseded by [NNNN](link) (date)`: previously accepted, then replaced by a newer, different decision recorded in ADR NNNN.
  - `Deprecated (date)`: previously accepted, then retracted, with no decision replacing it.
- **Numbering:** a new ADR gets the next sequential number (highest existing number plus one) as soon as it is proposed, so drafts can be referred to by number. Whoever merges an ADR to `main` is responsible for making sure its number isn't already taken there, and renumbers it first if it is. Once merged, an ADR's number never changes and is never reused. The one exception: if duplicate numbers reach `main` anyway, they are resolved by renumbering, ordering the ADRs by when they were created and by their dependencies (an ADR always has a higher number than any ADR it depends on).
- **Accepting:** a human maintainer decides whether to accept or amend an ADR. Acceptance is recorded by changing the ADR's status to `Accepted (date)`. Agents may draft and propose ADRs, and may accept, amend, reject, or deprecate one only when a human explicitly tells them to (for example, by invoking the `adr-accept` or `adr-amend` skill).
- **Changing course:** if an accepted decision's core still holds (e.g. "use library X") but some embedded decisions or direction change, amend it in place: edit it to read as the current decision, set its status to `Amended (date)`, and add a dated Retrospective entry with the original acceptance date (on first amendment), what changed, and why. If the core decision changes, write a new ADR; when it is accepted, the old ADR becomes `Superseded`. To retract an accepted decision without replacing it, mark it `Deprecated`.
- **Immutability:** once an ADR is accepted or rejected, its substance doesn't change except by amendment. Permitted edits:
  - changing an accepted or amended ADR's status line to `Amended (date)`, `Superseded by [NNNN](link) (date)`, or `Deprecated (date)`
  - amendments, as described under *Changing course*
  - non-material fixes (typos, formatting, broken links)
  - dated entries appended to the append-only section at the end: `## Retrospective` (how the decision has worked out in practice, or why it was amended, rejected, or deprecated)

  New information is added as dated entries rather than by altering what's there. A rejected proposal is revived by writing a new `Proposed` ADR, with a new number, that links to the rejected one.
- **Never delete** an ADR once it is merged to `main`. Record a rejected proposal as `Rejected (date)` instead, so its number stays taken. Unmerged drafts may be discarded.
- **Source of truth:** each ADR's own status line is the only authoritative record of its status, and its filename gives its number and title. There is no hand-maintained index; any index must be generated from the ADR files. [`README.md`](README.md) explains the process.
- **What needs one:** decisions that are hard to reverse, cross-cutting, or that a future contributor would ask "why?" about, as defined in `CONSTITUTION.md`. Routine fixes and feature-level details don't.
- **Binding:** contributors, human and agent, read the relevant accepted ADRs before architectural work and follow them.

## Considered options

### How to record decisions

- **No formal record (PR descriptions, chat, memory):** zero overhead, but the reasoning is scattered and hard to find, and agents can't see it at all.
- **Design docs in an external wiki or doc tool:** richer editing, but they drift from the code, aren't reviewed with the change, and aren't visible to agents working in the repository.
- **Single `DECISIONS.md`** with one section per decision. Low friction, but every addition touches the same file (merge conflicts), per-decision history is tangled in `git log`, heading anchors break on rename, superseded decisions are hard to mark cleanly, and agents must load the whole file to find one decision.
- **One file per decision in `docs/decisions/` (chosen):** slightly more ceremony per decision, but avoids the problems above, is versioned and reviewed with the code, and matches existing ADR tooling (adr-tools, log4brains, MADR).

### When to assign numbers

- **On acceptance:** parallel proposals never collide and rejected drafts leave no trace, but drafts have no stable name to refer to during discussion, and every acceptance needs a file rename and a repo-wide link fix-up.
- **On proposal, as in Nygard's original ADRs and adr-tools (chosen):** drafts can be referred to by number from the start, and acceptance is just a status change. Parallel proposals can collide on a number, which the merger fixes by renumbering before merging, and rejected proposals stay in the folder as `Rejected`.

## Consequences

- Decisions and their reasoning are discoverable in one place, reviewed through the normal PR process, and visible to agents through `AGENTS.md`.
- Every significant decision costs a short document and a review. Contributors have to judge what crosses the ADR bar, and that judgment will sometimes be wrong in both directions.
- Accepting an ADR takes extra steps: updating its status and re-checking other ADRs against it. The `adr-*` agent skills exist to make this routine.
- Mergers must check ADR numbers before merging. Parallel proposals occasionally collide on a number, and one of them must be renumbered and its links fixed. Rejected proposals stay in the folder as `Rejected`.
- Accepted and rejected ADRs can't be quietly edited. Changes to embedded details are made by amendment, which keeps one current document per decision but means an ADR's text can change after acceptance; its Retrospective and git history show how. Changes to a core decision need a new ADR, which adds files over time.

## References

- Michael Nygard, [Documenting Architecture Decisions](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions) (2011): the original ADR format.
- [MADR](https://adr.github.io/madr/) (Markdown Architectural Decision Records): source of the *Considered options* section.
- Joel Parker Henderson, [Architecture decision record (ADR)](https://github.com/joelparkerhenderson/architecture-decision-record): guidance on amending ADRs with dated entries and after-action reviews.
- [adr-tools](https://github.com/npryce/adr-tools): command-line tooling for Nygard-style ADRs.

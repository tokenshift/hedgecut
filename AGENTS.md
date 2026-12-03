# Agent Instructions

Instructions for AI coding agents working in this repository. Also read and follow [CONSTITUTION.md](CONSTITUTION.md), which applies to all contributors and takes precedence over this file.

## Agent Skills

The ADR and spec workflows below use the `adr-*` and `spec-*` skills. They're installed per user, not stored in this repository; if they aren't available to you, follow [`docs/decisions/README.md`](docs/decisions/README.md) and [`docs/specs/README.md`](docs/specs/README.md) by hand. Skills specific to this project, if any, live in `.agents/skills/`. When a task matches a skill's purpose, read its `SKILL.md` and follow its instructions and bundled scripts.

## Architecture Decision Records (ADRs)

ADRs live in [`docs/decisions/`](docs/decisions/), one file per decision; [`docs/decisions/README.md`](docs/decisions/README.md) explains the process. Use the `adr-*` skills to create and work with ADRs. You may draft and propose ADRs, but accept, reject, amend, or deprecate one only when a human explicitly tells you to, e.g. by invoking the `adr-accept`, `adr-reject`, `adr-amend`, or `adr-deprecate` skill (see [ADR 0001](docs/decisions/0001-record-architecture-decisions.md)).

### When to read ADRs

* **Before architectural work.** Before you design, plan, or make a change in an area an ADR might cover (storage, concurrency, interfaces, CLI/API contracts, config, dependencies, build/release), list the ADRs and their statuses (`adr-list`) and read the relevant ones (`adr-check`). Read only the ones that apply, not the whole folder.
* **When asked "why."** If someone asks why something is built the way it is, check the ADRs before you answer or guess.
* **Before suggesting an alternative.** Before you recommend replacing an existing approach, check whether an ADR already chose it and why.

Treat `Accepted` and `Amended` ADRs as binding constraints; an Amended ADR's Retrospective explains what changed and why. Ignore `Superseded`, `Deprecated`, and `Rejected` ADRs as guidance, except as history; for a Superseded ADR, follow the ADR that supersedes it.

### When to write an ADR

Write one when your work makes a decision that meets the bar in CONSTITUTION.md: hard to reverse, cross-cutting, or one a future contributor would ask "why?" about. Don't write ADRs for routine fixes or for changes that stay inside existing decisions.

## Specs

Feature specs live in [`docs/specs/`](docs/specs/), one folder per feature with `spec.md` (what/why) and `plan.md` (how); [`docs/specs/README.md`](docs/specs/README.md) explains the workflow. Use the `spec-*` skills to create, clarify, plan, and implement them. Before implementing a feature that has a spec, read its spec and plan; treat the acceptance criteria as the definition of done.

## Changelog

Follow [Changelog](CONSTITUTION.md#changelog) in the constitution. For each user-visible change, add a fragment in the same branch:

```sh
changie new --kind <Kind> --body "<one-line entry>"
```

`<Kind>` is one of `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, or `Security`. Add one fragment per distinct change; edit or delete the generated files in `.changes/unreleased/` while the branch is open. If a merge request changes nothing user-visible, ask the user to apply the `no-changelog` label instead (and rerun the pipeline, since labelling doesn't start one).

Run Changie as `changie` if it's installed on the system; otherwise run it as `go tool changie` (it's pinned as a tool in `go.mod`); if neither works, ask the user what to do.

Never edit `CHANGELOG.md`, and don't batch fragments, unless asked to prepare a release. To prepare one, run `changie batch <version>` (while below 1.0.0, give the version explicitly rather than `auto`, which treats Changed and Removed as major bumps), then `changie merge`, and commit the result.

## Writing code

Follow [Design and maintainability](CONSTITUTION.md#design-and-maintainability) and [Code style](CONSTITUTION.md#code-style) in the constitution. Write code an experienced human maintainer would be glad to inherit. In particular, avoid these habits common in AI-generated code:

* **Duplicating instead of reusing.** Search the codebase for an existing function, type, or pattern before writing a new one, and follow the conventions of the surrounding code.
* **Speculative and defensive code.** Don't add abstractions, configuration, fallbacks, or checks for situations that can't happen or weren't asked for.
* **Noise.** Don't add comments that narrate the code or the change ("// Added X", "// Now we loop over..."), debugging output, or commented-out code.
* **Sprawling changes.** Keep each change focused on its task. Don't reformat or rewrite unrelated code; note unrelated problems for the user instead.
* **Hiding problems.** Never silence errors, linters, warnings, or failing tests to make a change pass. Fix the cause, or stop and explain.

## Code layout

<!-- Where code, tests, and fixtures go. Replace with a link to the ADR once the layout is decided by one. -->

**Go:**

* Follow the module layout rules in the constitution's [Go language rules](CONSTITUTION.md#go): executables in `cmd/<name>/`, everything else in `internal/` by default, tests next to the code with fixtures in `testdata/`.

Don't add top-level directories ahead of need; when you add one, use the conventional name for the language.

## Build, test, and lint

Run these before reporting work as done; CI ([`.gitlab-ci.yml`](.gitlab-ci.yml)) runs the same checks, plus a `CGO_ENABLED=0` build of `cmd/hedgecut` for every target OS and architecture. Validate changes to `.gitlab-ci.yml` with `glab ci lint`.

<!-- Keep this list identical to what CI runs. -->

**Go:**

```sh
go build ./...
go vet ./...
go test -race ./...
golangci-lint fmt --diff        # gofmt + goimports; prints nothing when formatted
golangci-lint run ./...
```


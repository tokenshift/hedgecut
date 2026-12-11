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

`<Kind>` is one of `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, or `Security`. Add one fragment per distinct change; edit or delete the generated files in `.changes/unreleased/` while the branch is open. If a pull request changes nothing user-visible, ask the user to apply the `no-changelog` label instead; labelling reruns the changelog check.

Run Changie as `changie` if it's installed on the system; otherwise run it as `go tool changie` (it's pinned as a tool in `go.mod`); if neither works, ask the user what to do.

Never edit `CHANGELOG.md`, and don't batch fragments, except as part of a release (see [Releasing](#releasing)).

## Releasing

Follow [Versioning](CONSTITUTION.md#versioning) in the constitution. A release takes two steps, both run by GitHub Actions, so the release can be reviewed before it's published:

1. **Prepare.** The [`prepare-release`](.github/workflows/prepare-release.yml) workflow, run by hand from `main` with a `version` (e.g. `0.3.0`, no leading `v`), batches the changelog fragments into `CHANGELOG.md` and `.changes/<version>.md` on a `release/v<version>` branch and opens a pull request titled `Release v<version>`. GitHub holds that pull request's checks until a human approves them (**Approve and run workflows** on the pull request), because a workflow opened it.
2. **Publish.** Merging that pull request runs [`publish-release`](.github/workflows/publish-release.yml), which tags the merged commit `v<version>`, builds `hedgecut` for every target from it, and publishes a GitHub release with the binaries, their third-party license notices (`THIRD_PARTY_NOTICES.txt`), and SHA-256 checksums of both (`SHA256SUMS`) attached.

Only start either step when a human asks (agents: through the `/release` skills). Pick the version by the constitution's rules from the unreleased fragments: while below 1.0.0, MINOR for anything that adds or breaks behavior and PATCH for fixes only. Confirm it with the user, since the tag is permanent.

A version with a pre-release suffix (e.g. `0.3.0-rc.1`) is published as a GitHub pre-release. It keeps the fragments, so the final release lists them too, and the final release removes the pre-release sections from `CHANGELOG.md`.

Merge a release pull request only when its checks have passed and it's up to date with `main`, and always with a merge commit: a rebase merge can hide the release notes from `publish-release`. `release-complete` fails a final release's pull request if fragments were merged to `main` after it was prepared.

The workflows use the built-in `GITHUB_TOKEN`; there's no secret to set up. The repository needs **Settings → Actions → General → Allow GitHub Actions to create and approve pull requests** turned on and a `no-changelog` label, or `prepare-release` can't open the pull request.

### Agents

Use [`gh`](https://cli.github.com/).

**Prepare:**

```sh
git fetch origin
git status                                   # must be clean
git ls-tree --name-only origin/main .changes/unreleased/   # must list fragments
gh workflow run prepare-release.yml --ref main -f version=<version>
gh run list --workflow prepare-release.yml --limit 1       # get the run id
gh run watch <run id> --exit-status
gh pr list --head release/v<version>
```

Report the pull request link and its changelog for review, and ask the user to approve its workflows. Don't approve them yourself.

**Publish:** check the release pull request with `gh pr view <pr>` and `gh pr checks <pr>` (every check passed, up to date with `main`, mergeable), confirm with the user, then merge it with a merge commit, pinned to the reviewed commit:

```sh
gh pr merge <pr> --merge --match-head-commit <reviewed commit>
gh run list --workflow publish-release.yml --limit 1       # get the run id
gh run watch <run id> --exit-status
```

Report the tag, the release page, its six binaries, `THIRD_PARTY_NOTICES.txt`, and `SHA256SUMS`.

### Humans

**Prepare:** in GitHub, open **Actions → Prepare release → Run workflow**, keep the branch `main`, enter the version, and run it. On the pull request it opens, click **Approve and run workflows**, then review it; to change the changelog, edit `CHANGELOG.md` and `.changes/<version>.md` on the `release/v<version>` branch.

**Publish:** merge the release pull request with **Create a merge commit**. Watch the **Publish release** run in **Actions**; the release appears under **Releases**.

### When something fails

* **`prepare-release` fails:** fix the cause and rerun it. If it already pushed `release/v<version>`, delete that branch (and close its pull request) first.
* **`release-complete` fails:** fragments were merged after the release was prepared. Close the pull request, delete its branch, and prepare again.
* **`publish-release` fails before pushing the tag:** nothing was published. Fix the cause and rerun the failed run (`gh run rerun <run id>`).
* **`publish-release` fails after pushing the tag:** don't rerun it, and don't move or delete the tag. Finish by hand from a clean checkout of the tag: run `scripts/build-release.sh <directory outside the checkout> v<version>`, then create the release if it's missing (`gh release create v<version> --verify-tag --title v<version> --notes-file .changes/<version>.md`, adding `--prerelease` for a pre-release) and upload any missing files (`gh release upload v<version> <file>...`).

## Writing code

Follow [Design and maintainability](CONSTITUTION.md#design-and-maintainability) and [Code style](CONSTITUTION.md#code-style) in the constitution. Write code an experienced human maintainer would be glad to inherit. In particular, avoid these habits common in AI-generated code:

* **Duplicating instead of reusing.** Search the codebase for an existing function, type, or pattern before writing a new one, and follow the conventions of the surrounding code.
* **Speculative and defensive code.** Don't add abstractions, configuration, fallbacks, or checks for situations that can't happen or weren't asked for.
* **Noise.** Don't add comments that narrate the code or the change ("// Added X", "// Now we loop over..."), debugging output, or commented-out code.
* **Sprawling changes.** Keep each change focused on its task. Don't reformat or rewrite unrelated code; note unrelated problems for the user instead.
* **Hiding problems.** Never silence errors, linters, warnings, or failing tests to make a change pass. Fix the cause, or stop and explain.

## Writing documentation

Follow [Project README](CONSTITUTION.md#project-readme) in the constitution. When a change affects users, decide where its documentation belongs, in this order:

1. **Keys, mouse actions, options:** the help panel (`internal/tui/help.go`) and `--help`. Nowhere else.
2. **What the screen shows and how behavior works:** [`docs/guide.md`](docs/guide.md).
3. **The README:** only if someone trying Hedgecut for the first time needs it. Most features don't qualify. Don't add a paragraph per feature, and keep the Usage section to a screenful.

In a spec's plan, name the document each change goes in. Don't default to "update the README".

## Code layout

<!-- Where code, tests, and fixtures go. Replace with a link to the ADR once the layout is decided by one. -->

**Go:**

* Follow the module layout rules in the constitution's [Go language rules](CONSTITUTION.md#go): executables in `cmd/<name>/`, everything else in `internal/` by default, tests next to the code with fixtures in `testdata/`.

Don't add top-level directories ahead of need; when you add one, use the conventional name for the language.

## Build, test, and lint

Run these before reporting work as done; CI ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)) runs the same checks on every pull request, and also builds `cmd/hedgecut` with `CGO_ENABLED=0` for every target OS and architecture. Validate changes to `.github/workflows/` with [`actionlint`](https://github.com/rhysd/actionlint).

<!-- Keep this list identical to what CI runs. -->

**Go:**

```sh
go build ./...
go vet ./...
go test -race ./...
golangci-lint fmt --diff        # gofmt + goimports; prints nothing when formatted
golangci-lint run ./...
```


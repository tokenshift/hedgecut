# 0016. Release from GitHub: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-10

## Constraints

- [ADR 0006](../../decisions/0006-host-on-github-and-run-ci-on-github-actions.md), GitHub: releases move to GitHub Actions and keep review before publishing.
- [ADR 0004](../../decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md), Changie: the changelog is batched from fragments at release time and never edited by hand outside a release. This change adds one `Changed` fragment.
- [ADR 0005](../../decisions/0005-license-hedgecut-under-the-mit-license.md) and the constitution's **MIT license** constraint: `THIRD_PARTY_NOTICES.txt` accompanies the binaries, and a dependency with no license file stops the release.
- Constitution **Versioning**: the version and changelog are reviewed in a pull request, the tag points at the merged commit, and binaries are built from the tag. **Principle III**: six `CGO_ENABLED=0` binaries.
- Code layout (AGENTS.md): `scripts/` is the conventional directory for build scripts, added here because the release build is shared by two workflows.

No new ADR. This carries out the release half of ADR 0006 with the same two-step process the GitLab jobs used. The one new choice, which token the workflows use, is internal to the workflows and explained in a comment there.

## Approach

Three workflows replace the GitLab jobs, and `.gitlab-ci.yml` is deleted.

### Token

Every workflow uses the built-in `GITHUB_TOKEN`, so there's no secret to create, store, or rotate. Its one limitation is that pushes and pull requests it makes don't start other workflows, which would leave the release pull request with no checks. The prepare workflow works around that by starting CI on the release branch explicitly (`gh workflow run`, which `GITHUB_TOKEN` is allowed to do). CI gains a `workflow_dispatch` trigger for this. Its runs are on the release branch's head commit, so they show on the pull request. Anything the maintainer later pushes to the branch, including **Update branch**, triggers CI normally.

One-time setting (the maintainer): **Settings → Actions → General → Allow GitHub Actions to create and approve pull requests**. Without it, `gh pr create` fails with a permissions error.

### Prepare (`prepare-release.yml`)

Run by hand (`workflow_dispatch`) with one input, `version`. Running a workflow by hand needs write access to the repository. Steps, each stopping with a message on failure and before anything is pushed:

1. The run must be on `main` (`github.ref == 'refs/heads/main'`).
2. `version` matches `^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$`, the same check as the GitLab job.
3. Neither tag `v<version>` nor branch `release/v<version>` exists on the remote (`git ls-remote --exit-code`).
4. At least one fragment is in `.changes/unreleased/`. This check is explicit because `changie batch` allows empty releases by default.
5. Batch the fragments:
   - Pre-release (the version contains `-`): `changie batch <version> --keep`, so the fragments stay for the next release.
   - Final: `changie batch <version> --remove-prereleases`, which deletes the fragments and any `.changes/<version>-*.md` pre-release notes.

   Then `changie merge` regenerates `CHANGELOG.md`, and any pre-release sections disappear with their notes.
6. Commit as `github-actions[bot]` on `release/v<version>` and push.
7. `gh pr create --base main --title "Release v<version>" --label no-changelog`, with the version's notes as the body.
8. `gh workflow run ci.yml --ref release/v<version>`.

Permissions: `contents: write`, `pull-requests: write`, `actions: write`. A `concurrency` group, `prepare-release`, makes two runs queue rather than race. The second fails at step 3 if it's for the same version.

### Release completeness (`release-complete` job in `ci.yml`)

This runs when the pull request's head branch (`github.head_ref`), or the dispatched ref (`github.ref_name`), starts with `release/v` and the version has no `-`. It fails if `.changes/unreleased/` holds any fragment.

On `pull_request` events, GitHub checks out the pull request merged into the current `main`. That means fragments merged after preparing are caught even before the branch is updated, which is stricter than the GitLab job. Pre-releases skip this check, since they keep the fragments on purpose.

### Release build and cross-build

`scripts/build-release.sh <dir> <version>` builds the six binaries and writes `THIRD_PARTY_NOTICES.txt`, using the notices logic from the GitLab `.third-party-notices` job unchanged. It holds the only copy of the target list. `cross-build` runs it on every pull request, so a broken target or a dependency without a license file fails the pull request that introduces it, and `publish-release` runs it to build the release.

### Publish (`publish-release.yml`)

Runs on pushes to `main` that touch `.changes/*.md`. Permissions: `contents: write`. A `concurrency` group, `publish-release`, never cancels a run in progress.

1. Find release notes the push added: `git diff --no-renames --name-only --diff-filter=A HEAD^1 HEAD -- '.changes/*.md'`, with a full-history checkout. `--no-renames` matters: a final release deletes its pre-release notes and adds near-identical ones, which git would otherwise report as a rename. If there are none, exit successfully with nothing published, as on GitLab.
2. For a final version, fail if `.changes/unreleased/` still holds any fragment.
3. Run `scripts/build-release.sh "$RUNNER_TEMP/dist" v<version>`, outside the checkout. Untracked files in the checkout would make Go stamp a `+dirty` version, which `--version` would then show. Any failure here stops the job before a tag exists.
4. Tag `HEAD` `v<version>` (annotated) and push the tag.
   - The binaries are built before tagging, but from the same commit. Go stamps the version from the tag, so the tag is created locally before step 3 and pushed only after everything else has succeeded.
5. `gh release create v<version> --verify-tag --title v<version> --notes-file .changes/<version>.md` with all seven files, plus `--prerelease` when the version contains `-`. GitHub never marks a pre-release as latest, and `go install ...@latest` ignores pre-release tags when a final release exists.

## Changes

- `.github/workflows/prepare-release.yml`: new, as above.
- `.github/workflows/publish-release.yml`: new, as above.
- `.github/workflows/ci.yml`: add the `workflow_dispatch` trigger and the `release-complete` job, and make `cross-build` run `scripts/build-release.sh`. The comment on the trigger explains why it's there.
- `scripts/build-release.sh`: new. The cross-target build and the notices logic from `.gitlab-ci.yml`.
- `.gitlab-ci.yml`: deleted.
- `AGENTS.md`: rewrite **Releasing** for GitHub. Remove the "unavailable" note, replace `glab` with `gh`, and replace merge requests and pipelines with pull requests and workflow runs. Keep its structure: the two steps, an **Agents** section, a **Humans** section, and **When something fails**.
  - Agents prepare with `gh workflow run prepare-release.yml -f version=<version>`, then `gh run watch` and `gh pr list --head release/v<version>`.
  - Agents publish with `gh pr checks <pr>`, then `gh pr merge <pr> --merge --match-head-commit <reviewed sha>`, then watch `publish-release.yml`.
  - Recovery after the tag is pushed becomes `gh release create` and `gh release upload` from a checkout of the tag.
  - Also remove the old `RELEASE_TOKEN` paragraph, and add the one-time Actions setting above.
- `README.md`, **Installation**: add one line saying prebuilt binaries are on the GitHub releases page. A first-time user needs it, and AGENTS.md puts installation in the README.
- `.changes/unreleased/`: `Changed` fragment: "Release binaries are published as GitHub releases."

## Interface

- **New manual workflow** `prepare-release`, with input `version` (no leading `v`). It fails with a message for an invalid version, an existing tag or branch, no fragments, or a run from a branch other than `main`.
- **Release pull request** `Release v<version>` from `release/v<version>`, labelled `no-changelog`.
- **GitHub release** `v<version>`: the notes are `.changes/<version>.md`. Assets: `hedgecut-v<version>-<os>-<arch>[.exe]` for linux, darwin, and windows on amd64 and arm64 (the GitLab names), plus `THIRD_PARTY_NOTICES.txt`. Pre-releases are flagged as pre-releases.

## Documentation

- Release process, for agents and humans: `AGENTS.md`, **Releasing**.
- Where to download binaries: `README.md`, **Installation** (one line).
- The workflows' comments explain the token workaround and the pre-release handling. No change to `docs/guide.md` or the help panel: nothing in the program changes.

## Testing

The workflows can't run locally. Every workflow file is checked with `actionlint` before pushing, and `scripts/build-release.sh` is run locally. The acceptance criteria are then checked with real runs, in this order, with nothing permanent created until step 4:

1. **Invalid inputs** (prepare criteria: bad version, leading `v`, existing tag or branch, not on `main`):
   - Dispatch `prepare-release` with `v0.3.0`, `0.3`, and `0.2.1` (already tagged), each from `main`.
   - Dispatch it once from another branch.
   - Each must fail with its message and create no branch, pull request, or tag.
2. **No license file:** run `scripts/build-release.sh` locally against a throwaway module that depends on a module directory with no license file. It must fail and name the module. Publish and cross-build both rely on that exit status.
3. **Completeness check:** push a branch `release/v9.9.9` that leaves a fragment in `.changes/unreleased/` and open a draft pull request. `release-complete` must fail with its message. Close the pull request and delete the branch.
4. **End-to-end pre-release** (the spec's proving criterion): dispatch `prepare-release` with `0.3.0-rc.1`. Check that:
   - the pull request has the right title and label, and CI ran on it;
   - the changelog lists the fragments, and the fragments are still in the branch;
   - after a pushed edit, CI reruns and the edited notes are what's published;
   - after merging, the tag points at the merge commit, and the release is marked pre-release with seven assets and the right notes;
   - the linux/amd64 binary's `--version` prints `v0.3.0-rc.1`;
   - `go install github.com/tokenshift/hedgecut/cmd/hedgecut@latest`, run with access to the repository (and `GOPRIVATE=github.com/tokenshift` while it's private), doesn't install the pre-release. `@latest` resolves to v0.2.1, whose `go.mod` still has the GitLab module path, so Go stops with a module path mismatch. That's expected: v0.3.0 becomes the first release installable from the GitHub path.
   - It runs the same as it would on a public repository, since nothing above depends on visibility.
5. **No release notes:** the merge of this spec's own implementation pull request (a push to `main` that adds no `.changes/*.md`) must not start `publish-release`, or must exit with nothing published.
6. **Final release after a pre-release:** the real `0.3.0` is prepared after rc.1. Its changelog lists every fragment, `CHANGELOG.md` has no rc section, and the fragments are gone. Merging publishes it as the latest release. This happens at release time rather than before Done, but the steps are the same ones step 4 proved.
7. **Final release with fragments left on `main`:** this publish guard repeats `release-complete`'s check. It's verified by reading the step and running its shell locally against a checkout with and without fragments, rather than by merging a bad release.

## Risks

- **Checks dispatched by the prepare workflow might not show on the pull request.** GitHub shows check runs for the pull request's head commit whatever started them, but this is the least certain part. If it fails in step 4, the fallback is a fine-grained personal access token stored as a secret, used only to push the release branch, which makes the normal `pull_request` trigger fire. That fallback would need the maintainer to create and rotate the token.
- **The one-time Actions setting is easy to miss.** `gh pr create` fails without it, after the branch is pushed. The recovery step in AGENTS.md (delete the branch, rerun) covers this, and AGENTS.md lists the setting.
- **`changie batch --remove-prereleases`** hasn't been used in this project before. Step 6 is its first real use. Step 4's changelog should be checked with `changie batch 0.3.0 --remove-prereleases --dry-run` locally before merging rc.1.
- **Merge method:** any of GitHub's merge methods leaves the release commit's notes as an added file in the push, so publish detects it. A rebase merge of a multi-commit release branch pushes several commits at once. `HEAD^1` is then the release branch's own parent commit, not `main`'s previous tip, and the diff may miss the notes. AGENTS.md will say to merge with a merge commit (`--merge`).

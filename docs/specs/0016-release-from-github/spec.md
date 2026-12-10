# 0016. Release from GitHub

- **Status:** Ready
- **Created:** 2026-12-10

## Problem

Hedgecut moved to GitHub ([ADR 0006](../../decisions/0006-host-on-github-and-run-ci-on-github-actions.md)), but its release process still runs only on GitLab CI. Nothing can be released: the maintainer can't prepare or publish one, users can't download binaries for any release after v0.2.1, and the module path change from the move can't reach anyone through `go install`. The constitution still applies: a release's version and changelog are reviewed as a change of their own before publishing, its tag points at the commit with that reviewed changelog, binaries are built from the tag, and third-party license notices accompany the binaries.

## Principles

- **III (standalone and portable):** every release ships a ready-to-run binary for each supported OS and architecture (Linux, macOS, and Windows, each on amd64 and arm64), so users need nothing else installed.
- **Versioning (constitution):** a release is reviewed before it's published, the tag points at the reviewed commit, and binaries are built from the tag.
- **MIT license (constitution):** the license notices of Go and of every dependency linked into the binaries are published with them.

## User stories

1. As the maintainer, I want to start a release by giving only a version, and get a pull request with the generated changelog to review, so that nothing is published before I've approved it.
2. As the maintainer, I want merging that pull request to publish the release with nothing more to do, so that what I reviewed is exactly what gets tagged and built.
3. As an agent asked to release, I want AGENTS.md to give the exact GitHub commands for preparing, publishing, and recovering from failures, so that the `/release` skills work without improvising.
4. As a user with access to the repository, I want to download a binary for my platform from a GitHub release page, with the changelog for that version, so that I can install Hedgecut without Go.
5. As a user with Go and access to the repository, I want `go install github.com/tokenshift/hedgecut/cmd/hedgecut@latest` to install the newest release, so that installing from the README works.

## Acceptance criteria

Preparing:

- [ ] Given unreleased changelog fragments on `main`, when the maintainer starts a release with a version such as `0.3.0`, then a branch `release/v0.3.0` is pushed and a pull request titled `Release v0.3.0` is opened against `main`. It batches the fragments into `CHANGELOG.md` and that version's release notes, removes the fragments, and is labelled `no-changelog`.
- [ ] Given that pull request, then the project's checks (test, lint, cross-build, and the release completeness check below) run on it like on any other pull request.
- [ ] Given a pre-release version (e.g. `0.3.0-rc.1`), when the maintainer starts a release, then its changelog lists the unreleased fragments but keeps them, so the next release includes them too.
- [ ] Given earlier pre-releases of a version, when the maintainer starts that version's final release, then its changelog lists every fragment since the previous final release, and `CHANGELOG.md` no longer has the pre-release sections.
- [ ] Given a branch other than `main`, when the maintainer starts a release from it, then it fails and creates nothing.
- [ ] Given a version that isn't `MAJOR.MINOR.PATCH` with an optional pre-release suffix, or that has a leading `v`, when the maintainer starts a release, then it fails with a message saying what's wrong, and no branch, pull request, or tag is created.
- [ ] Given no unreleased fragments on `main`, when the maintainer starts a release, then it fails with a message saying there's nothing to release, and creates nothing.
- [ ] Given a version that is already tagged, or that already has a `release/v<version>` branch, when the maintainer starts a release with it, then it fails with a message naming the existing tag or branch, and creates nothing.
- [ ] Only someone with write access to the repository can start a release.

Reviewing:

- [ ] Given an open release pull request for a final (not pre-release) version, when fragments are merged to `main` after it was prepared, then the release completeness check fails with a message telling the maintainer to close it and prepare again.
- [ ] Given an open release pull request, when the maintainer pushes edits to its changelog, then its checks run again and the edited changelog is what gets published.

Publishing:

- [ ] Given a release pull request whose checks have passed, when it is merged, then without further action the merged commit on `main` is tagged `v<version>`, and a GitHub release named `v<version>` is published from that tag. Its notes are that version's changelog section, and it has six binaries attached (Linux, macOS, and Windows on amd64 and arm64) plus `THIRD_PARTY_NOTICES.txt`.
- [ ] Given a published release, when a downloaded binary is run with `--version`, then it reports that release's version.
- [ ] Given a version with a pre-release suffix (e.g. `0.3.0-rc.1`), when its release is published, then GitHub marks it as a pre-release and not as the latest release.
- [ ] Given a merge to `main` that doesn't add release notes, then nothing is tagged or published.
- [ ] Given a final release merge when unreleased fragments are still on `main`, then nothing is tagged or published, and the failure says why.
- [ ] Given a dependency linked into a release binary that has no license file, then publishing fails before anything is tagged.
- [ ] Given a published release, when a user with access to the repository runs `go install github.com/tokenshift/hedgecut/cmd/hedgecut@latest`, then that release is installed.
- [ ] The release process works the same whether the repository is private or public, and nothing in it depends on or changes the repository's visibility.

Proving it:

- [ ] Before this spec is marked Done, the whole process (prepare, review, merge, publish) is run end to end in the real repository with a pre-release version (e.g. `0.3.0-rc.1`). The pre-release meets every Publishing criterion above, and `go install ...@latest` doesn't install the pre-release.

Documentation and cleanup:

- [ ] AGENTS.md's release section describes the GitHub process for agents (with `gh`) and for humans (in the GitHub web interface), including recovery when publishing fails after the tag is pushed. It no longer says releasing is unavailable.
- [ ] The GitLab CI configuration is removed, and no project document still describes releasing through GitLab, apart from history (changelog, accepted ADRs, Done specs).

## Out of scope

- Republishing v0.1.0–v0.2.1 as GitHub releases. Their tags are on GitHub, and their binaries stay on the archived GitLab project.
- Package managers (Homebrew, Scoop, distribution packages), installers, and code signing or notarization.
- Enforcing the process with GitHub rulesets or required approvals. The maintainer relies on following the process, and the `/release` skills check readiness themselves.
- The repository's visibility. Who can download releases or `go install` Hedgecut follows from whether the repository is private or public, which is decided separately.
- Choosing the next version number. That follows the constitution's versioning rules at release time.

## Open questions

None.

# 0006. Host on GitHub and run CI on GitHub Actions

- **Status:** Accepted (2026-12-10)

## Context

- Hedgecut has been hosted at gitlab.com/tokenshift/hedgecut, with its Go module path, CI checks, and two-step release process all built on GitLab (`.gitlab-ci.yml`, `glab`, merge requests, GitLab releases and generic packages).
- On 2026-12-10 the project ran out of GitLab's free-tier CI minutes. Every job then failed with `ci_quota_exceeded`, blocking all merge requests and the v0.2.2 release. More minutes cost money or a self-hosted runner.
- GitHub Actions is free and unmetered on GitHub-hosted standard runners for public repositories. Hedgecut is public and MIT-licensed (ADR [0005](0005-license-hedgecut-under-the-mit-license.md)).
- A Go module's path is where `go install` fetches it from, so moving the code to another host also means changing the module path, or putting a vanity import path on a domain the project would have to maintain.
- Hedgecut is pre-1.0 with few users, so a breaking change now costs less than it ever will again.

## Decision

We will host Hedgecut at github.com/tokenshift/hedgecut and run its CI on GitHub Actions.

- The Go module path becomes `github.com/tokenshift/hedgecut`.
- GitHub Actions runs the checks GitLab CI ran: build, vet, race-enabled tests, golangci-lint, a build for every release target, and the changelog-fragment check from ADR [0004](0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md), skipped on pull requests labelled `no-changelog`.
- A GitHub ruleset on `main` requires pull requests and passing checks, replacing GitLab's "Pipelines must succeed".
- Release automation moves to GitHub Actions in a later change. That change will keep the constitution's rule that a release's version and changelog are reviewed before it's published. Releases are unavailable until it lands.
- The GitLab repository is archived rather than deleted.

## Considered options

- **Stay on GitLab and buy CI minutes, or run our own runner:** keeps everything as it is, but costs money or means maintaining a runner host for a small free project.
- **Stay on GitLab, run CI elsewhere:** splits code review and CI across two services, with less integration and more to configure.
- **Move to GitHub with a vanity import path:** `go install` would survive future moves, but needs a domain and a page to serve, and changes the module path now anyway.
- **Move to GitHub with a GitHub module path (chosen):** free CI and nothing extra to host. In exchange, the install path breaks once.

## Consequences

- **Breaking change for installs:** `go install gitlab.com/tokenshift/hedgecut/...` stops getting new versions. Releases up to v0.2.1 stay installable from the archived GitLab repository. The changelog calls out the move.
- **No releases until the release jobs are ported.** The pending v0.2.2 on GitLab is abandoned, and the next release is the first from GitHub. Porting replaces `glab` with `gh`, merge requests with pull requests, and GitLab releases with GitHub releases. It also moves the third-party license notices check, which until then runs nowhere.
- **The cross-target build runs on every pull request.** GitHub has no manual job within a pull request workflow, and the free minutes make it affordable. That catches broken targets earlier than GitLab's manual job did.
- **Adding or removing `no-changelog` reruns the changelog check.** ADR 0004's note that labelling doesn't start a pipeline no longer applies.
- **Open GitLab merge requests and issues don't migrate.** They have to be closed or re-filed by hand.
- **The project now depends on GitHub's free tier** in place of GitLab's. If it changes, a later ADR can move CI again, and the module path then only matters if the code leaves GitHub.
- AGENTS.md is updated to describe the GitHub workflows, pull requests, and `actionlint`. CONSTITUTION.md is unaffected.

## References

- [About billing for GitHub Actions](https://docs.github.com/en/billing/managing-billing-for-your-products/managing-billing-for-github-actions/about-billing-for-github-actions)
- [Go modules reference: remote import paths](https://go.dev/ref/mod#vcs-find)

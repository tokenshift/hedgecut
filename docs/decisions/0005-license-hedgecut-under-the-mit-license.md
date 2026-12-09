# 0005. License Hedgecut under the MIT License

- **Status:** Accepted (2026-12-08)

## Context

Hedgecut is developed in a public GitLab repository and published as prebuilt binaries on GitLab releases, but it has no license. Without one, default copyright applies: nobody else may legally use, modify, or redistribute the code, which rules out outside contributions, packaging by distributions, and reuse. The license must be chosen before the first release, and changing it later requires the agreement of every contributor whose code is affected, so it's hard to reverse.

Forces:

- **Dependencies are all permissive.** The Charm libraries (Bubble Tea, Lip Gloss, and their helpers, see [ADR 0003](0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md)) are MIT; `golang.org/x/*` is BSD-3-Clause; the remaining transitive dependencies are MIT, BSD, or Apache-2.0. None imposes copyleft, so any common open source license is compatible.
- **Hedgecut is a standalone end-user tool,** not a library. Its value to others is mostly running it, not embedding it, so the protection copyleft gives against proprietary forks matters less than for a library or service.
- **Low friction for contributors and packagers.** A small project benefits from a license people already know and that needs no legal review, no contributor agreement, and no per-file bookkeeping.

## Decision

We will license Hedgecut under the MIT License. We will add the standard MIT text as `LICENSE` at the repository root with the copyright holder's name and year, and state the license in the README. Contributions are accepted under the same license (inbound = outbound), with no contributor license agreement.

## Considered options

- **MIT:** shortest and most widely recognized permissive license; matches the Go TUI ecosystem Hedgecut builds on. No explicit patent grant.
- **Apache-2.0:** permissive with an explicit patent grant and patent retaliation clause. Longer, requires modified files to carry change notices and redistributors to preserve a `NOTICE` file; the patent protection is of little practical value for a filesystem cleanup tool with one main author.
- **GPL-3.0-or-later:** strong copyleft keeps every redistributed fork open. Discourages reuse in proprietary or permissively licensed projects and adds obligations for anyone shipping binaries, for little benefit to a standalone tool.
- **MPL-2.0:** file-level copyleft keeps changes to Hedgecut's own files open while allowing combination with other code. Less familiar, and its middle ground mainly benefits libraries.

## Consequences

- Anyone may use, modify, and redistribute Hedgecut, including in closed-source products, as long as they keep the copyright and license notice. We accept that proprietary forks are possible.
- Contributors and distribution packagers get a license they already understand; no CLA or per-file headers are needed.
- No explicit patent grant. If patent risk becomes real, relicensing to a license with one (e.g. Apache-2.0) needs agreement from contributors, which gets harder as the contributor list grows.
- Follow-up: add `LICENSE` and a README license section. The released binaries bundle the dependencies, whose MIT and BSD licenses require their notices to accompany binary distributions; release artifacts should ship those notices (e.g. a generated third-party notices file attached to each release).
- Any future dependency MUST be compatible with distribution under MIT (no GPL/AGPL code linked into the binary). This doesn't change CONSTITUTION.md on its own; add a rule there if dependency licensing becomes a recurring question.

## References

- [MIT License (SPDX)](https://spdx.org/licenses/MIT.html)
- [choosealicense.com](https://choosealicense.com/licenses/)

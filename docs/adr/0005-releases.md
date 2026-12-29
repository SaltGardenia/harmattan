# 0005: One changelog and one version

**Status:** accepted, 28 Dec 2026.

## Decisions
1. **`CHANGELOG.md` is the only place that says what changed.** The website's page and the notes on a GitHub release are made from it. GitHub's own notes can't be the source, because they stay inside GitHub.
2. **People write it, in the pull request that makes the change.** Notes made from commit messages, as release-please and semantic-release do, tell readers about our work, not theirs. The OpenSSF baseline asks for a log people can read.
3. **The newest heading in it is the version.** `cmd/release` writes that version into every file people copy. A test fails when a file disagrees, or when a new file names a version and isn't on the list.
4. **Publishing is one decision by one person.** The website and the MCP Registry follow a published release, never a merge. The website then never describes a version nobody can install.
5. **Rule changes raise the middle number**, because they can change an answer.
6. **Rule packs keep their own versions.** Programme packs name the national pack they were tested with, and shouldn't break when only a command changed.

## Evidence
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), [Semantic Versioning](https://semver.org), [release-please](https://github.com/googleapis/release-please), [OpenSSF baseline, August 2026](https://baseline.openssf.org/versions/2026-08-28), [publishing to the MCP Registry](https://github.com/modelcontextprotocol/registry/blob/main/docs/modelcontextprotocol-io/github-actions.mdx).

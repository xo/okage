# D122. A workflow publishes the release of a version tag

Status: Decided.

## Context

Until v0.27.0, a release needed the `gh` command on the machine of a
maintainer to make its page on GitHub. The tags up to v0.11.1 are annotated,
which means that they hold a message. The tags from v0.12.0 to v0.27.0 are
lightweight, and hold none. On 2026-12-25 the maintainers decided that a
workflow publishes the releases of each project.

## The decision

1. The workflow `.github/workflows/release.yml` starts when a tag that
   starts with `v` arrives on GitHub. It makes the release page, with the
   tag as the title and the message of the tag as the notes.
2. A version tag is an annotated tag. The workflow refuses a lightweight
   tag.
3. The approval of a maintainer to push the tag is the approval to publish
   the release.
4. The workflow does not run the tests and does not wait for them. Push the
   tag only after CI passes on its commit.
5. The workflow uses the token that GitHub gives to each run. No other
   credential is necessary.
6. A maintainer can start the workflow by hand on the Actions page, for a tag
   that has no release. The older tags stay as they are.

[`CONTRIBUTING.md`](../../CONTRIBUTING.md) holds the steps of a release.

## Why

The push of the tag is then the one step that publishes, and it needs a
maintainer. The notes are in the repository with the tag, and not only on
GitHub.

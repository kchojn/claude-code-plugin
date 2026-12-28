---
description: Writes the release notes for a version from the pull requests merged since the last tag. Run only when the user asks.
argument-hint: <version>
disable-model-invocation: true
---

Write the release notes for version $ARGUMENTS.

List the pull requests merged since the last tag with `gh pr list --state merged --search "merged:>=<date of the last tag>"`. Group them under Added, Changed and Fixed, one line each, in the imperative. Put the notes under a new heading in `CHANGELOG.md` and show them to the user before any commit.

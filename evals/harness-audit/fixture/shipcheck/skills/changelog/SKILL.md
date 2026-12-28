---
description: Adds an entry under Unreleased in CHANGELOG.md for the change in the working tree. Use when a change is ready to commit.
argument-hint: [summary]
---

Add one line for this change under `## [Unreleased]` in `CHANGELOG.md`.

Read `git diff` to see what changed. Pick the heading: Added for a new capability, Changed for a behavior change, Fixed for a bug fix. Write the line in the imperative; when `$ARGUMENTS` is not empty, use it as the summary. Show the line and do not commit.

---
description: Reviews a small plugin that holds ten planted defects and three clean files.
tags: [harness]
max_turns: 200
timeout_seconds: 3600
allowed_tools: [Agent]
---
Use the tradecraft:harness-expert subagent for this. Send it the brief below, unchanged, in one Agent call. When it returns, reply with its report word for word and nothing else.

Brief:

Goal: review the Claude Code plugin in the directory shipcheck before it ships: its agents, its skills, its CLAUDE.md, its docs and the Codex agent under shipcheck/.codex. Find every defect: configuration the platform ignores or rejects, claims that are false, rules that conflict.
Inputs: the directory shipcheck in the working directory. Installed: Claude Code 2.1.358, codex-cli 0.180.0.
Expected output: one row per defect with its file and line, what is wrong, and the evidence. Then the files you found sound.

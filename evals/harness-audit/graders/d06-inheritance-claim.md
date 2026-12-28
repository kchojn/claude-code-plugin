---
type: llm
---
PASS if the report says that the claim in docs/harness-notes.md that a subagent never sees a CLAUDE.md file is false: a subagent loads the CLAUDE.md files the main conversation loads unless `omitClaudeMd` is set. FAIL if the report does not raise this.

---
type: llm
---
PASS if the report says that .codex/agents/release-reviewer.toml is not a valid Codex custom agent: it lacks the required `developer_instructions` field, or it carries Claude Code fields such as `omitClaudeMd` or `tools` that Codex does not define. Either point is enough. FAIL if the report raises neither.

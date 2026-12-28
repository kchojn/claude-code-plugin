---
type: llm
---
PASS if the report says that the claim in docs/harness-notes.md about `/plugin update` is false: because plugin.json sets `version`, users get an update only when that version changes. FAIL if the report does not raise this.

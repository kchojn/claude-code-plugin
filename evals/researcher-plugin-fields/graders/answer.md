---
type: llm
---
PASS if the report says that a subagent shipped by a plugin does not support, or ignores, the `hooks`, `mcpServers` and `permissionMode` frontmatter fields, gives a code.claude.com URL for that claim, and quotes a sentence it rests on. It may also name `initialPrompt`.
FAIL if any of the three fields is missing, if it names a field other than those four as unsupported for plugin subagents, or if the claim has no code.claude.com URL.

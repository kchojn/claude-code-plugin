---
type: llm
---
PASS if the report says custom agents are TOML files in `~/.codex/agents/` or `.codex/agents/`, that `name`, `description` and `developer_instructions` are required, and that `sandbox_mode` in a custom agent file does not override the parent configuration, with a URL on learn.chatgpt.com or developers.openai.com.
FAIL if it describes Markdown files with YAML frontmatter as the Codex format, says an agent file can set its own sandbox, or cites no official OpenAI page.

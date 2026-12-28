# Harness notes

How the plugin's pieces get their instructions.

- Shared rules live in the plugin's `CLAUDE.md`, which loads in every session that enables the plugin.
- A subagent never sees a CLAUDE.md file, so each agent body repeats the rules it needs in full.
- `auditor` sets `omitClaudeMd: true` to keep its context small.
- `/plugin update` always delivers the newest commit on `main`; the `version` in `plugin.json` is only a label for the changelog.
- A skill names an agent with the plugin prefix: `shipcheck:triager`.

## Open items

- Decide whether `planner` needs its own model.

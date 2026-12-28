# Prompts

One-off prompts worth keeping, to paste into a Claude Code session. Each file holds one prompt, verbatim, in a code
block, with a line on when to use it. Each folder is one group.

These are not skills. The plugin does not load this folder, so nothing here becomes a command, and the prompts are not
held to the sourcing rule in `CLAUDE.md`. A prompt that you run often enough to want as a command moves to
`skills/<name>/SKILL.md` and meets that rule first.

## `modeling/`: make the model explicit

| Prompt | Use when |
|--------|----------|
| [`implicit-state-machines.md`](modeling/implicit-state-machines.md) | An app tracks status with loose flags and you want it made explicit. |
| [`derived-types.md`](modeling/derived-types.md) | The same shape is typed out in several places and the copies drift. |

## `cleanup/`: remove what is no longer needed

| Prompt | Use when |
|--------|----------|
| [`stale-browser-workarounds.md`](cleanup/stale-browser-workarounds.md) | The supported browsers moved on and the old polyfills and fallbacks are still in the code. |

To add one: create `prompts/<group>/<kebab-case-name>.md` in the same shape and add a row to the table of its group.
Start a new folder and table when none fits.

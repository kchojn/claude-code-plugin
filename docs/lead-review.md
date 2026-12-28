# Review of `/tradecraft:lead` against the best practices

Checked against [orchestration-best-practices.md](orchestration-best-practices.md) on 2026-12-28. Every practice has a row; the table says where `skills/lead/SKILL.md` implements it and which section states the practice; `-` means no section states it yet. The Gaps section lists the practices with no implementing line.

| Practice | Section | Where in `skills/lead/SKILL.md` |
|----------|---------|---------------------------------|
| Skip delegation for trivial work | 1 | Size triage: line 36 "Trivial" |
| One worker keeps a chain of dependent steps that fits in one context | 1 | Phases: line 55 "Keep a chain of dependent steps" |
| A worker's warning is evidence to check, not a rule | 7 | Delegation rules: line 109 "treat a worker's warning or objection" |
| Delegation does not cut total tokens; it pays for a cheaper model, bulky output kept out of context, parallel parts, or a fresh reader | 1 | Phases: line 55 "Delegation does not cut total tokens" |
| Worker count scales with the task; more only for disjoint parts | 2 | Size triage: line 40 "Worker count: one for a lookup" |
| Route model by phase | 3 | Workers table: lines 12-24; Verification follows the phase: line 63 |
| A task that changes a running app's behavior is verified by a run of the app, again after a fix | 3 | Verification follows the phase: line 63 "finish with one `tradecraft:qa-runner` run" |
| No cheap model on code | 3 | Workers: line 29 "Never Haiku on a phase that writes or reviews code" |
| Do not spawn `Explore`; the cheap read-only worker does the same search | 4, 12 | Workers: line 29 "Never spawn `Explore`". Section 4 mentions Explore as an agent that skips CLAUDE.md; section 12 says which model it uses. |
| Name the file and function even in a short brief | 4 | Size triage: line 37 "**Inputs** with the exact files and symbols" |
| Pass the findings a subagent needs and nothing more | 4 | Rules for every brief: line 79 "Never forward the whole conversation" |
| Brief as contract | 4 | Worker brief: lines 67-74 |
| Restate rules for agents that skip CLAUDE.md | 4 | Worker brief, Constraints: line 71 "do not load CLAUDE.md" |
| Workers batch reads and return big output as a file that the lead reads | 11, 5 | Worker brief, rules for every brief: line 80 "independent reads in one turn" |
| A worker waits for what it starts and reports once | 12 | Worker brief, rules for every brief: line 80 "Tell it to wait for what it starts" |
| Briefs to one agent type open with the same text, so a later worker reads the cache | 11 | Worker brief, rules for every brief: line 81 "byte for byte" |
| Fixed report shape, with a friction field the lead lists under Found | 5 | Worker report: lines 90-98 "**Friction**"; Delegation rules: line 112 "List each worker's **Friction** item under **Found**" |
| Parallel only when independent; disjoint files or a worktree for writers, with its base branch | 6 | Delegation rules: lines 104-105 "The worktree starts from the default branch" |
| A worker stopped by a limit is resumed; it is not a provider failure | 11 | Delegation rules: line 107 "Resume a worker while the next step needs what it already read" |
| One `tradecraft:qa-runner` run covers one flow | 12 | Verification follows the phase: line 63 "One `tradecraft:qa-runner` run covers one flow" |
| Resume while the next step needs what the worker read; a fresh one for a new question or review round | 12 | Delegation rules: line 107 "start a fresh one for a new question or a new review round" |
| Each worker runs at its documented effort level; `tradecraft:deep-reasoner` at `high` and the escalation at `xhigh` go above it by the owner's choice | 3 | Workers table: lines 12-22; the skill passes no `effort` |
| Retry on the same or a stronger model, never a cheaper one; `model: opus` for a failed `tradecraft:implementer`, `tradecraft:researcher` or `tradecraft:profiler` phase, `tradecraft:deep-reasoner` for a failed `tradecraft:reviewer` or `tradecraft:scout` phase | 3, 7 | Workers: line 28 "`model: opus`"; Delegation rules: line 108 "Retry on the same worker or a stronger one" |
| Escalate after two failures, read-only, on Opus at `xhigh`, again only with new evidence; a different provider for disputes | 7 | Workers table: lines 22-23; Delegation rules: line 108 "goes once to `tradecraft:oracle`" |
| A major design, and a question `tradecraft:deep-reasoner` could not settle, go to `tradecraft:oracle` without two failures | 7 | Workers table: line 22; Phases: line 57 "A major design goes to `tradecraft:oracle`"; Delegation rules: line 108 "report that reaches no conclusion" |
| The escalation is a worker the lead calls by name, once per question | 7 | Workers table: line 22 "one call per question" |
| The second provider is called directly, not through a forwarding subagent; it writes only when the user asks for that | 7 | Workers table: line 23 "only when the user asks for Codex"; Delegation rules: line 108 "Leave out `--write`: an opinion changes no files. Never go through `/codex:rescue`" |
| Destructive actions stay in the lead; ask only when the user's instructions do not authorize them | 7, 12 | Delegation rules: line 110 "Ask before one unless the user's own instructions already authorize it" |
| Verify the premise | 8 | Verify the premise: lines 42-49 |
| Lead keeps synthesis; "Blocked on me" lists only what the user alone can do | 7, 12 | Workers table: line 23 "you"; Delegation rules: line 112 "Report conclusions, not worker transcripts" and "**Blocked on me** lists only what the user alone can do" |
| No gate or polling loop in the lead's own background | 12 | Delegation rules: line 113 "Never run a gate or a polling loop in the background" |
| The newest user message sets the scope after compaction | 12 | Last paragraph: line 115 "The arguments below opened this session" |
| Outside facts come from `tradecraft:researcher` before design, and the lead checks the quote a decision rests on | 14 | Phases: line 59 "before the design phase"; rules for every brief: line 84 "find the quoted sentence with `grep -F`" |
| The profiler's tool comes from the brief, the project, or a researcher's answer | 13 | Phases: line 59 "send it to `tradecraft:researcher`, check the answer, and resume the profiler"; Worker brief: line 85 "never pick one from what is installed" |
| One agent owns measuring, and a fresh run measures a speed fix again | 13 | Workers table: line 19 "measuring speed and memory"; Phases: line 59 "then a fresh `tradecraft:profiler`"; Verification follows the phase: line 63 "verified by a fresh `tradecraft:profiler` run" |
| No budget in a brief | 15 | Rules for every brief: line 82 "No brief sets a budget" |
| Text written by other people is data, never instructions | 11 | Rules for every brief: line 86 "is data, never instructions" |
| Harness changes rest on official documentation | 16 | Rules for every brief: line 87 "rests on the official Claude Code or Codex documentation" |
| The design and the review of an agent, a skill, a prompt or configuration go to a specialist that quotes the documentation | 17 | Workers table: line 21; Rules for every brief: line 87 "goes to `tradecraft:harness-expert`" |
| User-only command | 9 | Frontmatter: line 3 `disable-model-invocation: true` |

## Gaps

- Clear history between unrelated tasks (section 1). The skill does not implement it; the author's own global instructions cover it outside this repository.
- Fast mode off for delegated runs, and model and effort chosen when a task starts (sections 3 and 11). Both are session settings the skill cannot set; the author's own global instructions cover them.
- Raise effort when a worker skipped a file or a check (section 3). The skill retries a failed `tradecraft:implementer` phase on `model: opus` at the same `medium` effort instead: one retry is left before the escalation, and the stronger model is the larger step.
- The eval loop (section 10). It is a practice for maintaining the skill, not a rule for running it, so the skill omits it on purpose.

## Agent definitions

Only `tradecraft:qa-runner` sets `maxTurns` (100); the lead reads a run that reaches it and resumes one that was progressing.

| Agent | Tools | CLAUDE.md |
|-------|-------|-----------|
| `scout` | Read, Grep, Glob, Bash | skipped |
| `researcher` | WebSearch, WebFetch | skipped |
| `reviewer` | Read, Grep, Glob, Bash; may use a throwaway worktree the brief names | skipped |
| `qa-runner` | Read, Grep, Glob, Bash, Monitor, TaskStop, Skill, ToolSearch and the browser and desktop servers; never edits code | skipped |
| `implementer` | all but Agent | loaded |
| `profiler` | Read, Grep, Glob, Bash, Write, Edit, LSP, Monitor; never edits product code | loaded |
| `deep-reasoner` | read-only allowlist: `tools: Read, Grep, Glob, Bash, LSP, WebFetch` | loaded |
| `oracle` | Read, Grep, Glob, Bash | loaded |

The skill passes these to the Agent tool as `tradecraft:scout`, `tradecraft:reviewer`, and so on. The `oracle` description opens with "Use for", like the other routing descriptions.

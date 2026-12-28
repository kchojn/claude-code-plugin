# PR review research

What the strongest published review systems do to catch real bugs without noise, and which of it `/tradecraft:pr-review` adopts. Each rule cites its source. Vendor numbers are self-reported unless marked otherwise.

## 1. Split finding from judging

- Claude Code's managed Code Review finds, verifies, ranks, then posts: "several agents examine the diff and the surrounding code in parallel", then "a verification step checks the candidate findings against the code and filters out false positives". `/code-review` is its local form, which in a terminal session runs as a background subagent. [Claude Code docs, code review; review a diff locally]
- The recipe of the built-in `/code-review` in the 2.1.299 binary, not re-verified on 2.1.358, runs independent finder "angles", each returning candidates with a file, line, summary, and concrete failure scenario, then one verifier per candidate. Its prompt states the reason: "finders that silently drop half-believed candidates bypass the verify step and are the dominant cause of misses." [Claude Code binary, code-review recipe]
- Cursor's first Bugbot ran eight passes over the diff, bucketed similar bugs, took a majority vote, then ran "a validator model to catch false positives". Later, a cautious agent "was too cautious", so they moved to aggressive prompts behind the validator. Resolution rate went from 52% to over 70%. [Building Bugbot]
- Anthropic's plugin launches 4 review agents in parallel (two Sonnet for `CLAUDE.md` compliance, two Opus for bugs), then validation subagents for the issues, and drops what was not validated. It has no score; an earlier version scored each issue 0 to 100. [claude-plugins-official code-review]
- Uber's uReview stages are generate, filter, validate, dedupe. A second prompt scores confidence with thresholds per category. 75% of comments were rated useful. [uReview]
- Ellipsis attaches evidence links to each candidate and runs a hallucination check against that evidence. [How we built Ellipsis]

Adopted: section 5 (recall-biased finder, every candidate with a failure scenario passes through) and section 6 (one precision-biased verifier that must cite `file:line` evidence). High-risk PRs get a second finder, in line with the managed review, where "several agents" work "in parallel". It reads the files in reverse order, after Bugbot's "different ordering of the diff" trick, a supplementary third-party source. [Claude Code docs, code review; Building Bugbot]

## 2. Precision over recall for anything published

- OpenAI: "Precision is more important for usability than recall." A finding is worth surfacing when P(correct) x cost saved exceeds the cost of human verification plus P(incorrect) x cost of a false alarm. Stylistic comments "may even incur negative utility." [Verifying code at scale]
- Greptile audited its comments: 19% good, 2% wrong, 79% nits. Prompting against nits also cut critical comments, and an LLM judge scoring 1 to 10 was "nearly random". What worked was blocking comments similar to three or more previously downvoted ones; address rate went from 19% to over 55%. [Make LLMs shut up]
- Qodo: exclusion lists failed; a single positive instruction, "only give suggestions that address major problems and bugs", with an empty list allowed, raised acceptance 50%. [Less is more]
- Google AutoCommenter: 80% of candidate comments landed on unmodified lines; restricting to changed lines cut the share of files commented from 6% to 1.3%. Suppressing 17 non-actionable categories raised the useful ratio from 54% to 66%. [AutoCommenter, arXiv 2405.13565]
- Claude Code's managed review lets a repository cap nits; its example `REVIEW.md` caps nits at five ("Report at most five Nits per review."). [Claude Code docs, customize code review]

Adopted: section 1 opens with the positive bar ("problems a maintainer would fix") and allows an empty list; the never-report list follows. Section 7 caps LOW findings at five. Section 6 gates publication at CONFIRMED with confidence 80, or PLAUSIBLE at HIGH or BLOCKER with confidence 70. Section 9 dedupes against earlier comments; angle H skips complaints the author already answered as intentional.

Superseded: the gate in `skills/pr-review/SKILL.md` section 6 posts CONFIRMED at any severity, and PLAUSIBLE as `[Optional]` inline at MEDIUM or higher, or at LOW with confidence at least 70 (section 28).

## 3. The bar for a finding

The Codex review rubric lists eight tests; a finding must meaningfully affect accuracy, performance, security, or maintainability; be discrete and actionable; not demand more rigor than the codebase shows; be introduced in the commit; be something the author would fix; rest on no unstated assumption; name provably affected code rather than speculate; and not be an intentional change. "If there is no finding that a person would definitely love to see and fix, prefer outputting no findings. Do not stop at the first qualifying finding." [Codex rubric.md]

Anthropic's plugin lists false positives to skip: pre-existing issues, anything a linter, type checker, or compiler catches, pedantic nitpicks, general quality concerns unless CLAUDE.md requires them, issues silenced by an ignore comment, intentional changes, and real issues on untouched lines. [claude-plugins-official code-review]

Anthropic's security review: "Only flag issues where you're >80% confident of actual exploitability." It excludes denial of service, rate limiting, resource exhaustion, and missing validation on non-security fields unless proven. Each finding carries an exploit scenario. [claude-code-security-review]

Adopted: section 1, including the security exclusions and the pre-existing BLOCKER exception.

## 4. What to look at

- Claude Code's managed review reads "the diff and the surrounding code, without building or running your code". [Claude Code docs, code review]
- The angles in the 2.1.299 binary, not re-verified on 2.1.358: line-by-line with the enclosing function in scope; removed-behavior auditor ("name the invariant it enforced, then search the new code for where that invariant is re-established"); cross-file tracer over callers and callees; language pitfalls; wrapper and proxy correctness; reuse, simplification, efficiency, altitude (root cause versus symptom, "special cases layered on shared infrastructure are a sign the fix isn't deep enough"), and conventions ("only flag a violation when you can quote the exact rule and the exact line"). Higher effort adds a gap sweep by "a fresh reviewer who has the verified list" focused on moved code that dropped a guard, flipped defaults, lock-scope changes, and setup/teardown asymmetry. [Claude Code binary, code-review recipe]
- An earlier version of Anthropic's plugin added git blame and history, prior PR comments on the same files, and guidance in code comments as separate reviewers. [claude-plugins-official code-review]
- OpenAI: diff-only review "often misses important context about the whole codebase and the interaction of the change with its dependencies"; repo access and execution catch more and raise fewer false alarms. Extra reasoning budget "mostly improves calibration and reduces false alarms." [Verifying code at scale]
- Greptile v3 recursively follows nested calls; v2's fixed flowchart missed third-file callees. [Greptile v3]
- CodeRabbit generates grep and ast-grep checks to confirm an assumption before commenting. [CodeRabbit]
- Google's reviewer guide: design first, then "does this CL do what the developer intended", complexity, "will the tests actually fail when the code is broken", naming, comments, consistency. [Google eng-practices]
- SWE-PRBench: models "detect only 15-31% of human-flagged issues on the diff-only configuration", yet every model degraded as context grew; a 2,000-token structured diff with a summary beat a 2,500-token full-context prompt. SWR-Bench attributes 48% of false positives to missing context. The fix is targeted context, not more of it. [SWE-PRBench, arXiv 2603.26130; SWR-Bench, arXiv 2509.01494]
- Matt Pocock's skill reviews on two axes, standards and spec, so one cannot mask the other. [mattpocock-skills code-review]

Adopted: angles A to L and the gap sweep in section 5; the verifier's Grep and test runs in section 6; the verifier on `deep-reasoner` (Opus) whenever a HIGH or BLOCKER candidate exists.

## 5. Severity, confidence, and the comment

- Codex priorities: P0 "only for universal issues that do not depend on any assumptions about the inputs", then P1 urgent, P2 normal, P3 nice to have. Comments are one paragraph, code under four lines, range of at most 10 lines, and must "clearly and explicitly communicate the scenarios, environments, or inputs that are necessary for the bug to arise". No praise. An overall verdict, "patch is correct" or "patch is incorrect", ignores nits. GitHub shows only P0 and P1. [Codex rubric.md; Codex cloud docs]
- An earlier version of Anthropic's plugin had these scoring anchors, which section 6 of the skill adapts: 0 false positive or pre-existing; 25 possibly real but unverified; 50 verified but minor or rare; 75 verified and likely hit in practice; 100 certain and frequent with direct evidence. The current command has no score; its links still use the full SHA with context lines. [claude-plugins-official code-review]
- Verifier verdicts in the 2.1.299 binary, not re-verified on 2.1.358: CONFIRMED (name inputs and wrong output, quote the line), PLAUSIBLE (mechanism real, trigger uncertain), REFUTED only when "constructible from the code". "PLAUSIBLE by default" for races, rare-path nils, boundary off-by-ones, partial failures. [Claude Code binary, code-review recipe]
- Anthropic cloud review posts a collapsed "Why this was flagged" section with the evidence. [Claude Code review docs]
- Codex prompting guide: findings first, ordered by severity with file and line; with none, "state that explicitly and mention any residual risks or testing gaps." [Codex prompting guide]

Adopted: sections 6, 7, 13, 14, and the `Residual risk` line in section 16.

## 6. Measured limits to keep in mind

- Third-party benchmarks disagree with vendor claims. PatchGuru measured Codex at 2 true positives in 23 warnings (precision 0.09); OpenCodeReview measured recall 5% and precision 28%. [arXiv 2602.05270; arXiv 2608.09290]
- Cursor ran 40 major experiments and "many changes, surprisingly, regressed our metrics"; they rely on an offline benchmark of real diffs with annotated bugs. [Building Bugbot]
- Greptile: "Both models find more bugs in code written by the other model than in code they wrote themselves." Opus volunteers 7 to 8 comments where Codex gives 1 to 2. [Greptile model inversion]

- A validator pass is not free. In a C++ defect-review study the validator cut the false-alarm rate from 94% to 75% but also cut key-bug inclusion from 37% to 20%. In security discovery, adversarial refuters killed 79% of 171 candidates, including an OpenSSL bug ten reviewers had unanimously endorsed; one empirical test settled it. [arXiv 2505.17928; Refute-or-Promote, arXiv 2604.19049]

Implication: the verifier keeps PLAUSIBLE findings at HIGH and BLOCKER rather than demanding proof, and may run the tests that settle them. The `Dropped:` list in section 16 of the skill, printed in both modes, exists so the gate can be tuned on real PRs rather than trusted.

Superseded: the verifier keeps PLAUSIBLE findings by the gate in `skills/pr-review/SKILL.md` section 6: every one at MEDIUM or higher, and one at LOW from confidence 70 (section 28).

## 7. Confidence is not severity

Lesson from the first run on a real PR: the verifier CONFIRMED a write-back bug that broke two promises in the PR's own comments, quoted the lines, then scored it 65 because the new store had no callers yet. The gate read 65 as "unsure it exists" and the run approved the PR. The cause was the rubric copied from Anthropic's plugin, whose 50 and 75 anchors mix "rare or minor" with "verified".

What the sources do:

- Codex keeps `confidence_score` (0.0 to 1.0) and `priority` (P0 to P3) as separate fields. [Codex rubric.md]
- Anthropic's security review keeps `severity` and `confidence` as distinct fields and gates only on confidence of exploitability. [claude-code-security-review]
- An earlier version of Anthropic's plugin folded both into one 0 to 100 score. That is the design the first version copied, and the one that failed. [claude-plugins-official code-review]
- Anthropic's cloud review posts low-severity findings inline as Nit, "A minor issue worth fixing", and "By itself, a review doesn't approve or block your pull request." Its example `REVIEW.md` caps nits at five. [Claude Code docs, reviewing pull requests; customize code review]
- Google: "Consider labeling the severity of your comments, differentiating required changes from guidelines or suggestions", with `Nit:`, `Optional:`, and `FYI:` prefixes, and reviewers "should favor approving a CL once it is in a state where it definitely improves the overall code health." [Google eng-practices, comments and standard]
- Counterpoint: Codex on GitHub "flags only P0 and P1 issues so review comments stay focused on high-priority risks." Where P2 and P3 go is not documented. [Codex cloud docs]
- No source covers new code with no callers. The rule that unused code gets no discount is this repo's own, from the run above: the author would still fix it, which is the Codex bar.

Adopted: section 6 scores confidence on existence only; every CONFIRMED finding is posted, with severity deciding blocking versus non-blocking; PLAUSIBLE MEDIUM items go in the review body, not inline; a confirmed violation of a contract the PR itself states is at least HIGH; a run that drops a CONFIRMED finding and approves is a failed run.

Superseded: PLAUSIBLE items no longer go in the review body. Section 10 of this document records the move to inline `[Optional]` comments, and `skills/pr-review/SKILL.md` section 6 holds the current gate.

## 8. Plausible findings and the review body

Second run on a real PR: the verifier marked a key mismatch between a draft check and the act that executes it as PLAUSIBLE, LOW, confidence 70, and the gate dropped it because PLAUSIBLE LOW had no path out. The mechanism was real: the preview shows the attached file, the executed call creates a document without it. Two fixes follow.

- Any PLAUSIBLE item with confidence 70 or more now reaches the review body, capped at five lines, never inline. The body list costs the author one glance; inline plausible nits are where Greptile measured 79% of comments as unwanted. [Make LLMs shut up]
  Superseded: plausible items post inline as `[Optional]`, as section 10 of this document records; `skills/pr-review/SKILL.md` section 6 holds the current gate.
- A silent divergence between what the user is shown and what is executed is at least MEDIUM. The Codex rubric's bar, "the author of the original PR would likely fix the issue", applies regardless of how narrow the triggering input is. [Codex rubric.md]

## 9. Bug-fix PRs and private rules

Third run, on a race fix: the verifier on its own ran the PR's new test against the old code and showed it failed there, then noted two sibling sinks with the same missing check outside the PR's scope. Both checks are now required rather than left to initiative. Separately, for the second run in a row the finder built candidates on the reviewer's private `CLAUDE.local.md` and dropped them later as not binding on a teammate; private files now enter the context pack only for the reviewer's own PRs.

- "Will the tests actually fail when the code is broken?" is Google's test question; for a fix PR the cheapest answer is to run the new test at the base SHA. [Google eng-practices]
- Google's reviewer guide expects the reviewer to look at the change's effect on the rest of the system, which for a fix means the other places the same defect lives. The Codex bar, "the author of the original PR would likely fix the issue", holds for a sibling occurrence even though the rubric excludes pre-existing bugs in general; it goes in the review body, not inline. [Google eng-practices; Codex rubric.md]
- The managed reviews read only repository files; local runs of both also load the user's own files: the local `/code-review` "follows your `CLAUDE.md`", `CLAUDE.local.md` "loads alongside `CLAUDE.md`", and Codex reads `AGENTS.md` in its home directory first. [Claude Code docs, review a diff locally; memory; Codex docs, AGENTS.md]

## 10. Where optional notes go

Fourth run: an approval with no confirmed findings carried a body of status lines plus two plausible notes, and it read as machine output on the PR. Plausible items that pass the gate now post inline, tagged `[Optional]`, capped at five, and never change the review event; an approval without confirmed findings has an empty body. This matches Google's advice to label minor comments at the comment itself (`Nit:`, `Optional:`) and Anthropic's cloud review, which posts Nits inline and blocks nothing. [Google eng-practices, comments; Claude Code review docs]

Superseded: `[Optional]` comments have no cap. No source or run backed the number five, and it could drop a finding.

## 11. Cost: cache, tools, and re-reviews

Cloudflare's write-up of tuning its review agents gives measured cost changes that carry over. [Obsessive inference optimization, Cloudflare]

- Workers on the same model share a prompt cache only when their requests open with the same text. Cloudflare moved repo-specific text after a shared prefix and saw first-request cache reads rise from 14-26% to 91-99.5%. Briefs now open with the shared rules and context pack, and the worker's own part comes last. This may let a later worker read an earlier one's cache; no run here has measured it.
- Tools a worker cannot use still cost tokens and calls: sub-reviewers that could see the comment-posting tool tried it in 57-76% of sessions. Finders and verifiers now run on the `reviewer` agent, or on `deep-reasoner` for the high-risk tier, instead of `general-purpose`. Both agents are read-only.
- In 64% of turns the model made a single tool call. The finder now issues its independent reads together in the first turn.
- About two-thirds of jobs were re-reviews. A re-review now covers only the commits since the reviewed head.
- `reviewer` runs at `medium` effort; section 26 has the runs.
- Cloudflare strips user-controlled boundary tags from the text it reviews so a PR body cannot steer the reviewer. The context pack now marks PR text, issue text, and comments as data, and every brief that carries them says so. [AI code review at Cloudflare]

## 12. Owner guidance, convergence, and thread state

The Claude Code team's write-up of how it reviews its own PRs, by Addy Osmani, Morgan Westlee Lunt and Qing Wang, adds four rules. [How the Claude Code team does code review]

- Code owners keep a `REVIEW.md` that says what matters in their code, limits nitpicking, and lists ignored paths. The context pack now reads it next to the other rule files.
- "Review has to converge." One CLI PR went through more than fifty rounds of review and fixes overnight, and about 59% of what the reviewer kept flagging was code present since its first pass. Re-reviews now exclude lines unchanged since the reviewed head, and from the fourth review the body asks the author to re-evaluate the approach.
- "Every finding has to be answered. You either fix it or resolve the thread with a reason." And "If a later commit fixes the issue, the finding clears on its own." A thread resolved with a reason is now final, and `--publish` resolves this account's threads the verifier marks fixed.
- "Some paths always need a person, anything owners have listed as sensitive and any CI workflow file." CI workflows, release, deploy, and auto-update code now triage as high-risk.

Not adopted: a vote among several agents to confirm findings (section 6's single precision-biased verifier already fills that role), and "An agent's approval never counts as a person's, either", which would stop this command from approving.

## 13. A comment a maintainer can scan

What the published tools put in an inline comment, and what readers complain about.

- Codex: a `[P1]`-style tag opens an imperative title of at most 80 characters; the body is one paragraph that states the scenario the bug needs; code chunks at most 3 lines; no praise; severity never overstated. A `suggestion` block only for concrete replacement code with the exact leading whitespace and no commentary inside. [Codex rubric.md; Codex review prompt]
- Anthropic's plugin: one comment per issue, a link with the full commit SHA and one line of context on each side, a committable suggestion only for small self-contained fixes and never for 6 or more lines or multi-location changes. [claude-plugins-official code-review]
- Anthropic's cloud review folds the evidence into a collapsed "Why this was flagged" section. [Claude Code review docs]
- CodeRabbit and Greptile fold their long content (committable suggestion, "prompt for AI agents"); PostHog turned the agent-prompt block off because it restated the finding. Reviews of both tools name verbosity as the main complaint. [CodeRabbit config; PostHog #105516; cubic, "How AI code review works"]
- GitHub: markdown inside `<details>` needs a blank line after `<summary>` and before `</details>`; a suggestion applies only to lines in the diff and cannot be applied on a deleted line; alerts (`> [!WARNING]`) are meant for one or two per page and their rendering in review comments is undocumented. [GitHub docs, collapsed sections; GitHub docs, commenting on a PR]
- Conventional Comments: one label, at most one decoration, never stacked. [conventionalcomments.org]

Adopted in section 13: the paragraph and fix line must stand alone; the fold is a fixed three-line list, `Trigger`, `Effect`, `Checked`, then the permalink and quoted lines, so the proof reads the same on every comment; optional `Also affected`, `Rule`, and `Spec` lines; a suggestion block of at most 5 lines and on diff lines only; no alerts, no footer.

## 14. Unattended runs

`/tradecraft:pr-review-watch` runs each review as its own `claude -p` process, from the Claude Code docs on headless mode and scheduled tasks.

- A prompt that starts with `/skill-name` expands the skill in `-p`; `--bare` would skip custom commands. [Claude Code docs, headless]
- `--permission-prompts none` denies anything that would prompt instead of hanging; `--disallowedTools` is the hard form of a "never edit" rule; `--strict-mcp-config` skips every configured MCP server, though the built-in `claude-artifacts` server can still load; `--no-session-persistence` keeps the run out of `/resume`. [Claude Code docs, CLI reference and permission modes]
- Tools a worker cannot use still cost tokens and calls, which is the reason for `--strict-mcp-config` and `--disallowedTools` rather than prose. [Obsessive inference optimization, Cloudflare]
- `/loop` passes a skill as its prompt only when the skill is model-invocable; `disable-model-invocation: true` turns the fire into plain text. A loop fires only between turns, and a recurring task expires 30 days after you create it (7 days before Claude Code 2.1.330). [Claude Code docs, scheduled tasks]
- Each review is a separate process because `timeout` bounds one process, so one stuck review cannot take the others with it. Subagents can start subagents, up to three layers deep by default, so nesting is possible and is not the reason. [Claude Code docs, subagents, "Let subagents spawn their own subagents"; CLI reference]
- The lock directory exists before the batch writes `lock/pid`. A second pass in that gap finds no pid, and reading that as a dead batch would remove a live lock, so a pid-less lock younger than ten minutes counts as live. [opinion: derived from steps 1 and 5 of `skills/pr-review-watch/SKILL.md`; the ten-minute bound is unmeasured]
- The Codex step for a disputed verdict follows `docs/orchestration-best-practices.md` section 7, so this document and that one together cover every rule in the command.

## 15. What a second reader found in the prompt

A Codex pass over the two command files, before any watcher run, found gaps a run would have hit. Adopted:

- Workers read the clone's working tree, not the PR head: `Read` and `Grep` on a clone checked out elsewhere review the wrong code. The lead now adds a detached worktree at the head SHA and briefs every worker with that path.
- An empty finding list from a finder that returned `BLOCKED` looked like a clean PR and could approve. A run with an unfinished phase now publishes nothing.
- A re-review counted only the findings of the new range, so a push that ignored an earlier HIGH earned an APPROVE. Earlier findings now stay CONFIRMED until the verifier marks them `FIXED`.
- Posting comments one by one could leave a half-published review that the next run treats as done. The review and its comments now go in one `POST .../pulls/{number}/reviews` call.
- Two PLAUSIBLE gates overlapped at HIGH; merged into one.
- The watcher's lock was check-then-write; `mkdir` is atomic. A review request can be withdrawn while the search index still lists it; the watcher now checks live `reviewRequests`. A `PENDING` review at the head counted as done; it no longer does. The daily window now starts yesterday UTC so a request just before midnight is not lost. One stuck review held the lock forever; `timeout` now bounds it.

Not adopted: tracking re-requests without new commits as a new review (the review at that head already exists); scaling severity down for rare triggers (section 7 argues the opposite); AGENTS.override.md discovery (Codex-specific).

## 16. Convergence on a real PR

Fifth lesson from a run: a 53-file PR got four reviews from this command in 21 hours, and the author asked for the ping-pong to stop. Matching each finding's lines to the commit that wrote them: rounds 1 to 3 flagged code present since the first commit, and only round 4 flagged the previous fix. The rule that unchanged lines are out of scope was in the command the whole time. Two clauses got around it. Round 2 ran after a force-push and round 3 after a merge of the base branch, and the text made both a full review. The finder brief also admitted "bugs in unchanged lines of a touched function", so a fix that touched a function reopened the whole function.

What the sources do:

- Anthropic's internal reviewer had the same failure: of what later rounds flagged, "about 59% of it was code that had been there since the reviewer's first pass." Fixes: "A round cap. After three rounds, the reviewer asks the author to step back"; "Diff-only re-review after the first few passes"; "No repeats of findings already posted"; a finding "clears on its own" when a later commit fixes it. PRs with five or more rounds fell from 8.9% to 1.5%, and mean reviews to pass from 2.08 to 1.32. [How the Claude Code team does code review]
- Claude Code's cloud review: a review after a push "focuses on what changed since the last review and posts fewer nits and pre-existing findings"; the body names what is "outside the scope of this re-review and not posted"; the next review "resolves its earlier thread when it judges the issue fixed"; a push with no new changes repeats nothing. [Claude Code docs, reviewing pull requests]
- Cursor Bugbot: "By default, Bugbot reviews only the changes since the previous Bugbot review" (`incremental: true`), and its pipeline ends with "Dedupe against bugs posted from previous runs." [Bugbot docs; Building Bugbot]
- CodeRabbit re-runs on each push and pauses automatic reviews after five reviewed commits. Greptile marks a comment addressed when a push touches its file and keeps unresolved findings in the summary. Copilot re-reviews only when configured to and "may repeat the same comments again". Codex posts only P0 and P1. None of them says whether it comments on unchanged lines. [CodeRabbit configuration; Greptile changelog; Copilot code review docs; Codex on GitHub]
- Google: approve "once it is in a state where it definitely improves" code health, "even if the CL isn't perfect". [Google eng-practices, standard]
- Two practitioner loops: "the reviewer reads only the commits since its last review, plus the code they touch", with a ledger of posted findings and exits on a round cap or no new blocking finding; and "the loop needs a cap, because a reviewer that is asked often enough will always find something." [How to make an agentic loop converge; Agentic code review loop]

Adopted in section 2, each step tested on the PR above:

- The new commits are `git rev-list --no-merges --right-only --cherry-pick <reviewed>...<head> ^<remote>/<base>`. `--cherry-pick` drops a commit the author only rebased; `^<base>` drops what a base merge brought in. Across the force-push it listed the 7 fix commits and not the rebased first commit; across the base merge it listed 9 author commits where the two-dot range held 55. A rebase or a base merge is no longer a full review, and an empty list ends the run.
- The finder gets the patches of those commits, not the PR diff, and reads enclosing functions to judge the new lines. Before verification, `git blame -s -L` at the head decides whether a candidate's line is new; on the PR above it put round 4's anchor on the fix commit and rounds 2 and 3's targets on original commits.
- An out-of-scope candidate is dropped unless the finder quotes the new line that changes what the old line does. A CONFIRMED BLOCKER gets one `Pre-existing` line.
- From the third review only CONFIRMED MEDIUM and above post, in the direction of the cloud review, which after a push "posts fewer nits and pre-existing findings"; no source sets the number three. [Claude Code docs, reviewing pull requests] Then the fourth asks the author to step back, as Anthropic's cap does. A LOW-only round posts COMMENT with no inline comments and a count, because section 14 of the skill forbids dropping a confirmed finding behind an approval. [opinion]

Not adopted: naming out-of-scope findings in the body as the cloud review does, since a count with no detail starts a thread without giving the author anything to act on; Greptile's rule that a push touching a file resolves its comment, which closes threads the fix did not address.

## 17. Limits and choices, with their basis

Every limit in the two review skills, and what backs it. "No source" means no cited source and no recorded run; change such a value when a run shows a better one.

| Limit | Where | Basis |
|---|---|---|
| From the third review, post only CONFIRMED MEDIUM and above | `pr-review` section 2 | Direction: the cloud review posts fewer nits after a push. The number three: no source. |
| From the fourth review, ask the author to step back | `pr-review` section 2 | "After three rounds, the reviewer asks the author to step back and reconsider the approach." [How the Claude Code team does code review] |
| One, two or three workers by tier, one verifier | `pr-review` section 4 | Section 26 measures one finder and one verifier. The second finder is below. |
| PLAUSIBLE at LOW posts from confidence 70 | `pr-review` section 6 | One run: section 8. Section 28 removed the floor at MEDIUM and above. |
| At most 5 LOW findings, the rest in one line | `pr-review` section 7 | The five is the example in the customize code review docs, not a default. |
| Escalate after two failures, `oracle` once | `pr-review` section 8 | Direction: "limit retries" [Unhobbling agent harnesses]. The numbers: no source. |
| Comment range at most 10 lines, title under 80 characters, paragraph code at most 3 lines | `pr-review` sections 10 and 13 | Codex rubric. |
| `suggestion` at most 5 lines, one line of context around evidence | `pr-review` section 13 | claude-plugins-official code-review command. |
| Review body of one sentence plus one line per item | `pr-review` section 14 | One run: section 10. |
| 15 minute interval | `pr-review-watch` | No source; an example the user sets. |
| A pid-less lock is stale after ten minutes | `pr-review-watch` step 1 | No source: section 14. |
| `--limit 1000` on the search | `pr-review-watch` step 2 | "the GitHub REST API provides up to 1,000 results for each search" [GitHub REST docs, search]. The pass says so when it reaches it. |
| One attempt per head | `pr-review-watch` step 3 | Recorded runs: sections 20 and 21. Section 28: a run that an API error with status 401, 403, 429 or 500 and above ended is not an attempt, and an attempted head is named in every pass. |
| Pause the batch on API status 401, 403, 429 or 500 and above | `pr-review-watch` step 5 | Section 28. That a plan's usage limit ends a run with status 429 is an assumption: no recorded run ended on an API error. An error with no status, such as a lost connection, does not pause and stays `failed`. |
| `-P 3`, three reviews at once | `pr-review-watch` step 5 | No source. The skill gives a reason, to drain a morning's requests without hitting rate limits. |
| `90m` timeout per review | `pr-review-watch` step 5 | Recorded runs: 334 reviews from 2026-11-03 to 2026-12-28 had a median wall time of 10.1 minutes and a longest of 44.1. |
| `-k 30s` after the timeout | `pr-review-watch` step 5 | No source. |

Choices that are not limits but also lack a measurement:

- The reviewing account can dismiss its own review through the REST API (`skills/pr-review/SKILL.md` section 14). The docs name "anyone with write permissions" and do not mention the reviewer. The REST docs add: "To dismiss a pull request review on a protected branch, you must be a repository administrator or be included in the list of people or teams who can dismiss pull request reviews." No run here has made the call; the failures table covers a refusal. Record the first run that does. [GitHub REST docs, pull request reviews]
- `deep-reasoner` at `high`, `oracle` at `xhigh`, and `implementer` at `medium` (`agents/`). `medium` is the documented starting level; `high` and `xhigh` are the owner's choice, above a lead at `medium`. Section 26 measures review work only. Change one when a run shows a better value.
- Second finder on the high-risk tier (`skills/pr-review/SKILL.md` section 4). Set after Bugbot's reordering trick (section 1); the verification post says adding a second reviewer is "often a worse approach than tuning the primary". No run here compares one finder with two. [How the Claude Code team thinks about verification]

## 18. Rule files come from the base

The context pack named rule files by path and workers read them in the head worktree, so a PR could change `REVIEW.md` or `CLAUDE.md` and be judged by its own edit.

- "If a change can modify the check that judges it, the check is broken." Anthropic's Code Review reads `REVIEW.md` "from the base or default branch, never from the pull request's changes". [How the Claude Code team thinks about verification]

Adopted in section 2: rule files are listed and read at the base SHA, with `git show <base sha>:<path>`. A rule file the PR adds or changes is reviewed as part of the diff and binds the next PR, not this one.

## 19. Approving a LOW-only PR

A LOW-only round posted COMMENT, so a PR with nothing but minor findings waited for a person when the review had found nothing worth blocking on.

- Google: approve once a change "definitely improves the overall code health", even if it "isn't perfect"; a comment marked "Nit:" is optional and does not block. [Google eng-practices, standard]
- Of Claude Code's managed Code Review the docs say: "By itself, a review doesn't approve or block the pull request. To set who has to approve based on the review's result, use a Claude Approvals policy file." Its check run concludes neutral. This command approves anyway, as it already did with no findings, because the owner chose that on 2026-11-17. [Claude Code docs, code review] [opinion]
- Copilot code review submits only comment reviews, so its feedback never counts toward a required approval. [Copilot code review docs]
- GitHub branch protection can dismiss an approval when a push or a merge-base change alters the diff; that is the guard against commits added after an approval, and it is a repository setting, not something this command controls. [GitHub docs, protected branches; OpenSSF SCM best practices]
- Practitioners who let a bot approve gate it on what the change touches, not only on the bot's findings, and approve after CI passes; a rule that counted only resolved bot comments could not tell test fixtures from billing logic. [Rewind, AI approval; Augment, approval guardrails] Bot approval invites automation bias: a polished PR draws a quick approval where it most needs a close look. [Codacy, automation bias]

Section 22 adds two more conditions to this gate.

Adopted in section 14: CONFIRMED LOW only approves, with the LOW comments on the same review; the high-risk tier from section 3 still gets COMMENT. Every APPROVE passes a gate read at the race check: no failed check, no merge conflict, no `[Optional]` finding at MEDIUM or above. A failed gate posts COMMENT with a one-line reason.

Not adopted: withholding approval while a check is pending, because a review rarely outlasts CI, the next review of the same head stops at once, and required checks still block the merge; withholding a zero-finding APPROVE on the high-risk tier, which this command has always given.

## 20. Finders run in the foreground

A headless review on 0.9.0 (`claude -p "/tradecraft:pr-review <url> --publish"`, started by the watcher) ended with the line "Both finders are running", cost about 4 USD, and posted nothing. The result file it left for that head made the watcher skip the PR on the next pass, so the failure also blocked a retry.

- Claude Code's headless docs say a `claude -p` run "can stay open to wait for background work", but the wait is bounded: background subagents keep the run open "until each one finishes or the 10-minute cap ends the wait", and under `--bare` "Claude can't run background commands or background subagents". They also say a subagent's long command that moves to the background at its timeout lets a run "exit with code 0 before the command finishes". [Claude Code docs, headless, "Background tasks at exit" and "Start faster with bare mode"]
- The docs therefore do not say the run ends with the turn, and the recorded run did not isolate which of these ended it. A finder in the foreground removes every one of them: the turn cannot end before the finder's report is in it.

Adopted in section 4 of the skill: finders go in one message, in the foreground, never with `run_in_background`; the verifier still waits for all of them. Not adopted: a retry rule in the watcher for a result with no review, which would spend about 4 USD per pass while the cause stands.

Section 21 replaces the foreground rule: a run on 0.10.0 still started its finders in the background and lost them.

## 21. A headless review waits for its workers and has the budget to finish

Headless reviews of two high-risk PRs, started with the watcher's command on 2026-11-23 and 2026-11-24, posted nothing three times. Each left a result file with `is_error: false`, and a watcher result of that kind uses up the head's one attempt. The second and third runs of PR B were started by hand, on plugin 0.10.0 and Claude Code 2.1.331; the third changed three settings and posted. Two older result files, from 2026-11-10 and 2026-11-17, end the same way as the second run: a first line that says the finders are still running, and no report. [measured, result files under `~/.cache/pr-review-watch/results/`]

| run | cost | ended | cause or setting |
|-----|------|-------|-------|
| PR A | 8.68 USD | after both finders, no verifier | budget: about 1.40 USD of the 10 USD cap was left |
| PR B, first run | 9.03 USD | after both finders, no verifier | budget: about 1 USD of the cap was left |
| PR B, second run | 5.42 USD | lead's turn ended 71 seconds in, with the line "Two finders are reading" | stderr: "Background tasks still running 10m after the last turn (subagent ...); stopping them. Set CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 to wait indefinitely." |
| PR B, third run | 15.67 USD | posted `REQUEST_CHANGES` with 4 findings after 29 minutes and 15 lead turns | run by hand with `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0`, `--max-budget-usd 25` and `timeout 90m` |

- The second run of PR B ran under the section 20 rule and still started both finders in the background. The docs say why the rule cannot be relied on: "With nothing configured, a subagent other than web-fetch that Claude spawns from your main conversation starts in the background", and under `claude -p` "Claude can wait, on its own judgment or when you ask". Waiting is the model's choice on each run, not a setting of the skill. [Claude Code docs, sub-agents, "Run subagents in foreground or background"]
- A background finder is not lost by itself: "A background subagent's results reach Claude as a completion notification in a later turn", and a `-p` run "stays open until each one finishes or the 10-minute cap ends the wait". The cap is `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS`: "Ceiling in milliseconds on idle waiting for background work, such as subagents and workflows, after the final turn in non-interactive mode with the -p flag. Idle waiting starts over each time Claude takes a turn to handle a background result. Default: 600000, or 10 minutes. [...] Set to 0 to wait indefinitely." A finder on a large diff runs longer than ten minutes with no lead turn in between, so the default ends the run. [Claude Code docs, headless, "Background tasks at exit"; environment variables]
- `--max-budget-usd` counts subagent spend, and "Once spend reaches the cap, spawning another subagent fails with Budget limit reached, and Claude Code stops background subagents that are still running". The verifier is the last spawn, so a cap that is too low always costs the whole review. [Claude Code docs, CLI reference]
- Of the 49 recorded reviews that used workers and posted under the 10 USD cap, the costliest took 8.19 USD and 12 took more than 7 USD. Two more reached 8.68 and 9.03 USD before the verifier. The cap sat inside the normal range of the tier it had to cover. [measured, same result files]

Adopted:

- The watcher starts each review with `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0`; its `timeout` is the outer bound. The README shows the same variable for a review started by hand.
- Section 4 of the skill no longer asks for the foreground. The lead ends its turn while finders run in the background, continues on their completion notices, and never verifies or publishes on a partial set.
- `--max-budget-usd 25`: the third run of PR B needed 15.67 USD to post, so the cap leaves that review about 9 USD of room and still bounds a runaway.
  Superseded: section 28 removes the cap.
- The watcher's report prints `not posted` with the run's `Mode:` line for a result with no `Review:` line or `Review: none`. Before, the batch report printed such a run's `Findings:` line, which read like a finished review.

Not adopted:

- An automatic second attempt for a result that posted nothing: it spends up to the cap again on every such head, and a review a project rule withheld would run again on every pass. The user deletes the result file to ask for one. Section 28 adds one case that is not an attempt: a run that an API error with status 401, 403, 429 or 500 and above ended.
- `CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1`, which the docs say makes Claude wait for subagents: it also removes background shell commands, and no run here has tried a review under it.
- A lower cap with the verifier on a cheaper model: no run here compares verifiers, so the routing in section 4 of the skill stays.

## 22. Running PR code and approving need a trust check

Two steps of a review act outside the review: a test run executes the PR's code, and an APPROVE can let GitHub merge. Neither had a condition on who wrote the code or on what the merge waits for.

- A local watch runs commands such as the tests on the user's machine, under the user's credentials, so Osmani says to run it only on a repository where you trust everyone who can land changes on the base branch. With auto-merge on, a change the watch makes can be what lets GitHub merge, and text in a pull request can sway a review. [A practical guide to shipping with Claude Code, Osmani, 2026-11-24]
- `gh pr view --json` offers `isCrossRepository` and `autoMergeRequest`, and has no `authorAssociation` field. `autoMergeRequest` is `null` when auto-merge is off. [measured, gh 2.105.0, 2026-11-25]
- A branch in the repository can only be pushed by someone the repository gave write access, and the review trusts the repository's writers. A fork PR is code from anyone, and a test run executes it on this machine under the user's credentials, unattended when the watcher started the review. `isCrossRepository` tells the two apart without a field the CLI does not have. [opinion: derived from the two lines above]
- `git worktree add` runs the clone's `post-checkout` hook inside the new tree. On a scratch repository, plain `git worktree add --detach` ran the hook once and `git -c core.hooksPath=/dev/null worktree add --detach` ran it zero times. A hook manager that reads its config from the checked-out tree would run the PR's code. [measured, git 2.56.1, 2026-11-25]
- `$TMPDIR` expands to a different directory inside and outside the Bash sandbox. In the dry run of this skill on its own PR, the worktree did not land where the workers were told to look. [measured, dry run of this skill on its own PR, 2026-11-25]

Implication: the review runs a test from the PR only when `isCrossRepository` is `false`; for a fork PR the verdict rests on reading, a candidate only a test run could settle stays PLAUSIBLE, and `Residual risk` says `tests not run: fork PR`. An APPROVE carries no auto-merge condition: section 25 gives the reason. The lead resolves the gate once and puts `Test runs: allowed` or `Test runs: not allowed (fork PR)` in the context pack, the verifier brief and every section 8 brief, so a worker that was not told never runs a test. On a fork PR a HIGH or BLOCKER candidate that stayed PLAUSIBLE only because the test run was withheld also blocks an APPROVE, with `Approval withheld: tests not run on a fork PR.`: without that, the candidate drops under the confidence gate, a PR with no CI checks counts as no failed check, and the review approves. The review body then carries `Tests not run: fork PR.`. Both worktrees are added with `-c core.hooksPath=/dev/null`, and the lead hands workers the absolute path it read back. Section 2, section 6, section 8 and section 14 of the skill carry these rules.

Not adopted: a check on the author's association with the repository. `gh pr view --json` has no such field, but `gh api repos/<owner>/<repo>/pulls/<number> --jq .author_association` returns it (`OWNER` on this repository) [measured, 2026-11-25]. It adds nothing to this gate, because a same-repository branch already implies write access. Also not adopted: running fork tests in a sandbox, which no run here has tried.

## 23. Named failures and the cost of a review

Two gaps showed up when the skills were read against Uber's agent-skill work: a skill said what to do on the happy path and left a failure to the model's judgment, and a rule change had no number beside it.

- A skill should carry an error recovery section: a table of named failures and their fixes, where "try again" does not count. [How Uber Evals 1 Million Agent Skill Invocations a Month, Uber Engineering, 2026-11-24; the post names https://www.uber.com/us/en/blog/optimizing-ubers-agent-skills/ as its home, which was not read]
- Uber measures each skill's cost per invocation and compares it before and after a change. [same post; upstream, not re-measured]
- Agents file a structured report when a tool, flag or doc misbehaves: what the agent tried, what it expected, what happened, what would fix it. One of their fixes was a pull request skill that waited for CI checks on a repository that has none until it timed out. [same post; upstream, not re-measured]
- A watcher result file (`claude -p --output-format json`) carries `total_cost_usd`, `num_turns` and `duration_ms` at its top level. [measured, 2026-11-25]

Implication: `skills/pr-review/SKILL.md` section 17 and a `Failures` section in `skills/pr-review-watch/SKILL.md` name each failure, how it shows and what to do, and never answer with "retry" alone; a PR with no checks counts as no failed check and the review never waits for one. The watcher's report appends cost, lead turns and minutes to every PR's line, read from the result file with one `jq` command, so a rule change shows its effect on a review's cost. `num_turns` counts only the lead's own turns: 3 turns on a 5.08 USD run, so the number is labeled `lead turns`. [measured, 2026-11-25] When Codex cannot run (no credits), a fresh `tradecraft:reviewer` briefed with the code and not the lead's conclusion gives the second opinion, because the point of the escalation is a reader that has not seen the verdict; a different provider is lost, and `Residual risk` says so. [opinion] A worker report gets a `Friction` field (`docs/orchestration-best-practices.md` section 5), so a tool or doc that misbehaved reaches its owner.

Superseded: `num_turns` and `duration_ms` describe the last turn of a run with background workers, not the review. The report drops lead turns and takes minutes from the batch's own clock (section 28).

Not adopted: Uber's per-invocation cost comparison as an automated check; the watcher prints the numbers and a person compares them.

## 24. A change request that outlives its findings

On a real PR this command requested changes at one head for two HIGH findings, then re-reviewed two pushes later, found all six earlier findings fixed and two new LOW ones, and posted COMMENT with the body `2 findings, highest LOW. Mergeable.` The PR stayed blocked.

- The PR's `reviewDecision` stayed `CHANGES_REQUESTED` and its merge state `BLOCKED` after the COMMENT, with two approvals at the head on a branch that needs two. [measured, 2026-11-26]
- The branch rule had `dismiss_stale_reviews_on_push` on. Four pushes dismissed another reviewer's approval as stale and left the change request in force. [measured, 2026-11-26]
- "If a person with admin permissions chooses the Request changes option in a review, then that person must approve the pull request before the pull request can be merged", and when that reviewer is not available "anyone with write permissions for the repository can dismiss the blocking review". [GitHub docs, about protected branches] [official doc] The REST docs add a condition: "To dismiss a pull request review on a protected branch, you must be a repository administrator or be included in the list of people or teams who can dismiss pull request reviews." [GitHub REST docs, pull request reviews] [official doc]
- A review is dismissed with `PUT /repos/{owner}/{repo}/pulls/{pull_number}/reviews/{review_id}/dismissals`; `message` is required and `event` can only be `DISMISS`. [GitHub REST docs, pull request reviews] [official doc]
- The COMMENT came from the high-risk rule in section 19, which writes no reason in the body, and the run also held an `[Optional]` rated HIGH that the summary line `highest LOW` did not show. The owner could not tell from GitHub why the approval was missing. [measured, 2026-11-26]
- The wording follows the prompting guide: give the reason beside the instruction ("Claude can generalize from the explanation") and say what to do, not what to avoid. [Claude prompting best practices] [official doc]

Implication: `skills/pr-review/SKILL.md` section 14 dismisses this account's standing change request before it posts a COMMENT, when no earlier finding at MEDIUM or above is still open and no `[Optional]` of the run is HIGH or BLOCKER; otherwise, and when GitHub refuses the call, a still-stands line with the reason opens the body. On the PR above the rule keeps the block, for the `[Optional]` rated HIGH, and says so. A LOW-only COMMENT on the high-risk tier opens with `Approval withheld: high-risk tier.`, and the line names every reason that holds, with the severity of an `[Optional]` that blocks the approval.

Not adopted: approving a LOW-only round on the high-risk tier to clear the change request, because section 19 withholds that approval on purpose; dismissing with an `[Optional]` at HIGH or BLOCKER open, because the block would lift on a defect of that size that no one settled; leaving the change request for a person to dismiss, because an unattended run then blocks a PR whose findings are all fixed.

## 25. Auto-merge is a writer's decision, not a reason to withhold

Section 22 withheld an APPROVE, and section 24 a dismissal, while auto-merge was on, because the approval "can be the last condition and GitHub merges with no person acting". Reviews that found nothing posted COMMENT with `Approval withheld: auto-merge is on.`, and the owner had to approve by hand what the review had already cleared.

- "People with write permissions to a repository can enable auto-merge for a pull request." A person the repository trusts asked for the merge. [GitHub docs, automatically merging a pull request, read 2026-12-21] [official doc]
- "Auto-merge is disabled if someone without write permissions pushes new changes to the head branch", so a fork author cannot add code under a writer's standing request. [same page] [official doc]
- "Auto-merge merges a pull request automatically after all required reviews and status checks pass." The approval being the last condition is the feature working as the writer set it up. [same page] [official doc]
- With auto-merge off, the same approval meets the same required review and the same writer merges with one click. The gate removed no approval that would have been wrong; it moved the click. [opinion: derived from the lines above]
- CodeRabbit's automatic approvals, off by default, approve when the latest commit is reviewed, required threads are resolved, its pre-merge checks pass and risk limits hold. The page says the feature "does not merge the pull request, and your Git provider's other merge requirements still apply", and names no auto-merge condition. [CodeRabbit docs, automatic approvals, read 2026-12-21] [official doc]
- Copilot can "submit an approving review that satisfies your repository's required-approval rule" once approvals are enabled; the page names no auto-merge condition. Claude Code's managed review "doesn't approve or block the pull request" at all. [Copilot code review concepts; Claude Code docs, code review; both read 2026-12-21] [official doc]
- Two watcher reviews on one repository posted COMMENT with this reason as the only one. [measured, result files under `~/.cache/pr-review-watch/results/`, 2026-12-21]

Implication: `skills/pr-review/SKILL.md` section 14 no longer reads `autoMergeRequest`, for an APPROVE or for dismissing a standing change request, and section 11 no longer fetches it. The other conditions of the approval gate stay: a failed check, a merge conflict, an `[Optional]` at MEDIUM or above, the fork rule of section 22 and the high-risk rule of section 19. Osmani's warning that text in a pull request can sway a review is a reason for those conditions and for the fork test gate, not for this one: it holds equally with auto-merge off.

Not adopted: keeping the gate, because it withholds every clean approval on a repository that uses auto-merge as its normal way to merge; keeping it for fork PRs only, because a writer enabled auto-merge there too and a later push from the fork turns it off; a flag to switch the gate on, because no run here shows a case it would have caught; keeping it on the dismissal alone, because an APPROVE lifts the same change request and a COMMENT would then be stricter than an APPROVE.

## 26. Model and effort for finding and verifying

Recorded runs on 2026-12-22 with Claude Code 2.1.354. The decision rule was set first: the setting that finds the most wins, and a tie or a gap of one goes to the cheaper setting.

**Find.** Eight Django commits, each of which introduced a bug that a later commit fixed and named as a regression: `cd385e6b8c16`, `2f7f30c320b6`, `4bbc27c8686f`, `7ff7fcc05088`, `856c91532676`, `0c634de4e695`, `0804aed32017`, `ecb2b77b4989`. The fixes landed between 2026-11-12 and 2026-12-07, after the models' training data ends. Each run saw a repository with two commits, the parent and the change, and got sections 1 and 5 of the skill as its brief. An Opus judge that did not know the setting compared each candidate list with the real fix.

| Model, effort | Bugs found | Candidates per run | Cost per run | Time per run |
|---------------|------------|--------------------|--------------|--------------|
| Sonnet 5.6, `medium` | 14 of 16 | 3.0 | $0.15 | 34 s |
| Sonnet 5.6, `high` | 14 of 16 | 3.4 | $0.21 | 53 s |
| Opus 5.6, `low` | 14 of 16 | 3.9 | $0.37 | 43 s |
| Opus 5.6, `medium` | 14 of 16 | 4.1 | $0.46 | 56 s |
| Opus 5.6, `high` | 14 of 16 | 4.3 | $0.60 | 77 s |
| Opus 5.6, `xhigh` | 7 of 8 | 4.5 | $0.91 | 133 s |
| Fable 5.2, `high` | 7 of 8 | 5.6 | $1.43 | 187 s |

Every setting missed the same bug, `7ff7fcc05088`: a `ValueError` that a caller outside the diff does not catch.

**Verify.** The same eight bugs as claims, once against the change and once against the change with the real fix applied, plus two lists that mix true and false claims about seeded code, run twice. Sonnet 5.6 at `medium`, Sonnet 5.6 at `high` and Opus 5.6 at `medium` each kept 16 of 16 true claims and refuted 24 of 24 false ones, for $0.06, $0.07 and $0.12 a run.

- `reviewer` runs on Sonnet at `medium`, the documented starting level. [Effort parameter]
- The high-risk tier keeps an Opus finder beside the Sonnet one, and an Opus verifier for HIGH and BLOCKER candidates. These runs show no gain from it. It stays because a wrong verdict there blocks or releases a merge, and the runs are too few to rule out a rare miss.
- Limits: one Python project, changes of 37 to 553 lines, and scores at the ceiling, so the runs show that a dearer setting adds nothing on bugs like these. They do not rank the models on harder ones. Each worker ran as its own session, not as a subagent.

## 27. Audit of the prompts and the harness

`/doctor prompt-audit`, `/claude-api prompt-audit` and `/claude-api harness-audit` ran on this repository on 2026-12-22 with Claude Code 2.1.354. Each finding was checked against the files, the docs or a reproduction before it was taken.

- Claude Code replaces `$0`, `$1` and `$2` in a skill body with the skill's arguments, "shorthand for `$ARGUMENTS[N]`". With a clone root as the argument the watcher's `cd "$0"` became `cd "~/code"`; `${0}` stays as written. [Claude Code docs, skills] [measured]
- `git worktree add` refuses a path that exists, so a worktree left by a killed run blocked the next review of that PR. The path now carries the head, and a run that meets an existing path adds its own beside it. It does not remove the old one, because another review may be using it. [measured]
- The watcher printed `failed` for a run cut by its timeout and dropped the `Residual risk:` line. It now prints `capped` with the reason, and the line.
- Section 7 of the skill said a rare trigger makes a defect MEDIUM, and section 6 said it never lowers severity. Section 15 here had already rejected scaling severity down for rare triggers, so the MEDIUM wording went.
- The verifier could read callers but was told to run a single search, and only for a HIGH or BLOCKER candidate. The limit now covers the test run alone.
- `deep-reasoner` had a denylist, so it inherited every MCP tool while reading PR text by others. It now has an allowlist. It still loads CLAUDE.md, so the context pack says which rule files count.
- The unattended run could commit, push or merge if the model ignored its rules. Deny rules now stop the plain commands. They match text, so `gh api` can still merge: a token that cannot write contents is the real limit.

One high-risk dry run on a public Django pull request, once before these edits and once after: 6 findings with 1 HIGH for $2.86, then 8 findings with 3 HIGH for $2.73. `deep-reasoner` ran at `medium` in both. Two of the 8 were already raised on the PR. One run on each side shows that the flow works, not that it finds more. [measured]

Not adopted: moving the watcher's steps into a shell script, because it replaces a working flow and needs its own test against GitHub; `omitClaudeMd` on `deep-reasoner`, because `/tradecraft:lead` needs the project's rules there; splitting the review skill to survive compaction, because no recorded review compacted.

## 28. Limits that dropped work, and how a headless result is read

Decided by the owner on 2026-12-28: a limit with no source goes, and a safeguard that stays must never drop work without saying so. The 336 result files under `~/.cache/pr-review-watch/results/` were read that day. [measured]

| what a result file shows | files |
|---|---|
| a `Review:` line, `is_error: false` | 274 |
| a `Review:` line, `is_error: true` | 42 |
| no `Review:` line, `is_error: false` | 16 |
| no `Review:` line, `is_error: true` | 2 |
| not valid JSON | 2 |
| a permission denial marked `auto_mode_unchecked` | 44 |
| `earlier_results` present | 18 |
| `api_error_status` other than `null` | 0 |

What the docs say about the result of `claude -p --output-format json`:

- After background work starts another turn, `result` holds only the last turn's text, and from Claude Code 2.1.353 "the `earlier_results` array lists Claude's answers from earlier turns", oldest first. [documented: Claude Code docs, headless]
- A run that a failed sign-in or a rate limit ended has `is_error: true` and `subtype` still `success`; `result` then holds the error text. [documented: Claude Code docs, headless; Agent SDK, agent loop, "Handle the result"]
- `api_error_status` is "the HTTP status code of the API error that terminated the conversation", and `null` or absent when no API error ended the turn. [documented: Agent SDK, TypeScript reference]
- A `success` result also has `is_error: true` when auto mode could not check an action, which shows as a permission denial with `auto_mode_unchecked`. `CLAUDE_CODE_DISABLE_UNCHECKED_ACTIONS_ERROR=1` keeps `is_error` false there, from Claude Code 2.1.337. [documented: Agent SDK, TypeScript reference; Claude Code docs, environment variables]
- `duration_ms` and `num_turns` are listed with no scope. In these files the high-risk median of `duration_ms` is 1.9 minutes against 18.8 minutes of wall time, and a 5.08 USD run shows 3 turns: both describe the last turn. [measured]

So the watcher printed `failed` for 42 finished reviews, would print `not posted` for a report that a later turn pushed into `earlier_results` (none of the 18 files shows that yet), and printed minutes and turns that belong to one turn.

Fetching into a shared clone, on git 2.98.0 in a scratch repository: the remote's base branch moved, then 8 fetches of one clone started together, 30 rounds. [measured]

| fetch command | failed |
|---|---|
| `git fetch origin main feature` | 210 of 240 |
| the same with `core.filesRefLockTimeout` and `core.packedRefsTimeout` at 60000 | 210 of 240 |
| `git fetch --refmap= origin main feature` | 0 of 240 |
| `git fetch --refmap= --no-tags origin main feature` | 0 of 240 |

Every failure read `cannot lock ref 'refs/remotes/origin/main': is at <sha> but expected <sha>`. Git's lock timeout is "the length of time, in milliseconds, to retry when trying to lock an individual reference", default 100. [documented: git-config, `core.filesRefLockTimeout`] It does not apply here: the loser got the lock and found that the ref had moved since it read it, so waiting longer changes nothing. An empty `--refmap` makes git "ignore the configured refspecs and rely entirely on the refspecs supplied as command-line arguments", so the fetch brings the objects and writes no remote-tracking ref. [documented: git-fetch, `--refmap`] A clone whose remote sets `tagOpt = --tags` still wrote a tag ref on such a fetch; with `--no-tags` it wrote none. [measured] The commit at the base tip was in the clone after such a fetch. [measured]

Adopted:

- No spending cap on a review. A cap of 10 USD ended two reviews before their verifier (section 21), and a review cut at a cap posts nothing after spending all of it. Under the cap of 25 USD no recorded review was cut, but one posted at 24.97 USD, 0.03 under it; another posted at 43.18 USD, and the files do not record the flags it ran with. `timeout 90m` stays as the one bound on a stuck review: the longest of 334 recorded reviews took 44.1 minutes.
- No request-age window. The search has no `--updated` filter and step 3 no longer reads the PR timeline. Two checks keep a PR from a second review at one head, and both were there before: a review by this account at the head, and a result file for the head.
- A backlog runs most recently updated first, three at a time, and the rest queue. [recommendation: the PRs somebody touched last are the ones somebody is waiting on]
- A head that was attempted and has no review is named in every pass, with the way to try it again. Before, it was counted as handled and never shown. Every pass that found a request prints how many are to review, reviewed, attempted, without a clone, or not yours (a request that names a team, or that is gone).
- A run that an API error ended with status 401, 403, 429 or 500 and above, and that left no `Review:` line, is not an attempt: the batch renames its files to `.paused.json` and `.paused.err`, writes `paused`, and skips the reviews not yet started. The next pass on the `/loop` timer takes them again. Those statuses are about the account or the API, so every later review in the batch would fail the same way and use up its head. Any other status stays `failed`: a request the API refuses for its size is about that PR.
- The report is the last answer in `earlier_results` and `result` that holds a `Review:` line. A posted review is tested for before `is_error`, and the run starts with `CLAUDE_CODE_DISABLE_UNCHECKED_ACTIONS_ERROR=1`. Minutes come from `seconds=`, which the batch writes beside `exit=`; lead turns are gone from the line.
- A PLAUSIBLE finding at MEDIUM or higher posts as `[Optional]` at any confidence. The floor of 60 had no source, and with it a PLAUSIBLE HIGH at 55 was dropped. More approvals will be withheld, because section 14 of the skill withholds on an `[Optional]` at MEDIUM or above. The floor of 70 at LOW stays: section 8 records the run behind it.
- The review fetches with `--refmap= --no-tags` and reads the base tip with `git ls-remote`, in place of waiting five seconds and trying once more. The re-review scope excludes `^<base tip>`.
- The batch feeds `xargs` three NUL-ended fields per PR (`xargs -0 -n 3`). With one line per PR, `xargs` split a clone path at its space: the review never started, its result went under the wrong name, and the PR came back in every pass. [verified by a run against a scripted `claude`, before and after]
- A `lock` that is missing after a failed `mkdir` is an error to print, not a running batch. "Writes anywhere else, such as directly in your home folder, can fail" inside the Bash sandbox, and `find` on a missing directory prints nothing, which step 1 read as a young lock. The skill says to run its state, `gh` and batch commands with the sandbox off. [documented: Claude Code sandboxing] [verified by a run: `mkdir` under `~/.cache` printed `Operation not permitted`]
- The review adds and removes its worktrees with the sandbox off. In a headless session on Claude Code 2.1.358, macOS, `git worktree add --detach` inside the sandbox printed `could not create directory of '.git/worktrees/<name>': Operation not permitted` and wrote nothing. [verified by a run] The public pages do not state it, so the check is a run, again when the pin moves.

Not adopted:

- A cap of 60 USD: a number from two reviews, and it keeps the failure where a review is cut before it posts.
- `CLAUDE_CODE_RETRY_WATCHDOG=1`, which the docs give for unattended sessions "to keep retrying `429` and `529` capacity errors": the review would wait inside its 90 minutes, and a wait that outlasts them ends as `capped` and uses up the head. The pause hands the wait to the `/loop` timer. [documented: Claude Code docs, errors]
- A second automatic attempt for every `failed` run: a failure that is about the PR would run again in every pass and hold up the rest.
- A longer git lock timeout: measured above, it does not help.
- A lock around the fetch: more state to go stale, for a collision the fetch no longer has.

## Sources

- [Effort parameter - Claude Developer Platform](https://platform.claude.com/docs/en/build-with-claude/effort)
- Claude Code built-in `/code-review` recipe, extracted from the `claude` 2.1.299 binary (strings `Angle A`, `PLAUSIBLE by default`, `Sweep for gaps`), not re-verified on 2.1.358
- [Claude Code review docs](https://code.claude.com/docs/en/code-review)
- [Claude Code docs, headless](https://code.claude.com/docs/en/headless), [errors](https://code.claude.com/docs/en/errors), [environment variables](https://code.claude.com/docs/en/env-vars), [sandboxing](https://code.claude.com/docs/en/sandboxing); Agent SDK, [agent loop](https://code.claude.com/docs/en/agent-sdk/agent-loop) and [TypeScript reference](https://code.claude.com/docs/en/agent-sdk/typescript)
- [git-fetch](https://git-scm.com/docs/git-fetch), [git-config](https://git-scm.com/docs/git-config)
- [GitHub REST docs, search](https://docs.github.com/en/rest/search/search)
- [Claude Code docs, review a diff locally](https://code.claude.com/docs/en/code-review-local), [customize code review](https://code.claude.com/docs/en/code-review-customize), [memory](https://code.claude.com/docs/en/memory)
- [Codex docs, AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md)
- [Unhobbling agent harnesses](https://claude.dev/blog/unhobbling-agent-harnesses/)
- [claude-plugins-official code-review command](https://github.com/anthropics/claude-plugins-official/blob/main/plugins/code-review/commands/code-review.md)
- [claude-code-security-review prompts](https://github.com/anthropics/claude-code-security-review)
- [Codex review rubric](https://github.com/openai/codex/blob/main/codex-rs/prompts/templates/review/rubric.md), also embedded in the `codex` 0.162.1 binary
- [Codex cloud code review](https://developers.openai.com/codex/cloud/code-review)
- [Codex prompting guide](https://developers.openai.com/cookbook/examples/gpt-5/codex_prompting_guide)
- [A practical approach to verifying code at scale, OpenAI](https://alignment.openai.com/scaling-code-verification/)
- [Building Bugbot, Cursor](https://cursor.com/blog/building-bugbot)
- [Make LLMs shut up, Greptile](https://www.greptile.com/blog/make-llms-shut-up)
- [Greptile v3 agentic code review](https://www.greptile.com/blog/greptile-v3-agentic-code-review)
- [Greptile model inversion](https://www.greptile.com/blog/model-inversion)
- [How CodeRabbit delivers accurate reviews](https://www.coderabbit.ai/blog/how-coderabbit-delivers-accurate-ai-code-reviews-on-massive-codebases)
- [Less is more, Qodo](https://www.qodo.ai/blog/effective-code-suggestions-llms-less-is-more/)
- [How we built Ellipsis](https://www.nsbradford.com/blog/how-we-built-ellipsis)
- [uReview, Uber](https://www.uber.com/us/en/blog/ureview/)
- [AutoCommenter, Google](https://arxiv.org/abs/2405.13565)
- [What to look for in a code review, Google](https://google.github.io/eng-practices/review/reviewer/looking-for.html)
- [How to write code review comments, Google](https://google.github.io/eng-practices/review/reviewer/comments.html), [The standard of code review](https://google.github.io/eng-practices/review/reviewer/standard.html)
- [PatchGuru](https://arxiv.org/pdf/2602.05270), [OpenCodeReview](https://arxiv.org/abs/2608.09290)
- [SWE-PRBench](https://arxiv.org/abs/2603.26130), [SWR-Bench](https://arxiv.org/abs/2509.01494), [Defect-focused review](https://arxiv.org/abs/2505.17928), [Refute-or-Promote](https://arxiv.org/abs/2604.19049)
- [Obsessive inference optimization, Cloudflare](https://blog.cloudflare.com/obsessive-inference-optimization/)
- [AI code review at Cloudflare](https://blog.cloudflare.com/ai-code-review/)
- mattpocock-skills `code-review` skill, installed plugin cache
- [Codex review prompt, public copy](https://gist.github.com/cbh123/ce4893a10ed2b87a89d9114b08118a08), [Codex on GitHub](https://learn.chatgpt.com/docs/third-party/github)
- [CodeRabbit configuration reference](https://docs.coderabbit.ai/reference/configuration), [PostHog #105516](https://github.com/PostHog/posthog/pull/105516), [How AI code review works, cubic](https://www.cubic.dev/blog/how-ai-code-review-works)
- [Greptile, your first PR review](https://www.greptile.com/docs/code-review/first-pr-review)
- [GitHub docs, collapsed sections](https://docs.github.com/en/get-started/writing-on-github/working-with-advanced-formatting/organizing-information-with-collapsed-sections), [commenting on a pull request](https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests/commenting-on-a-pull-request), [basic formatting syntax, alerts](https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github/basic-writing-and-formatting-syntax)
- [Conventional Comments](https://conventionalcomments.org)
- [Claude Code docs: headless](https://code.claude.com/docs/en/headless), [CLI reference](https://code.claude.com/docs/en/cli-reference), [permission modes](https://code.claude.com/docs/en/permission-modes), [scheduled tasks](https://code.claude.com/docs/en/scheduled-tasks), [skills](https://code.claude.com/docs/en/skills), [sub-agents](https://code.claude.com/docs/en/sub-agents), [environment variables](https://code.claude.com/docs/en/env-vars)
- [How the Claude Code team does code review, Addy Osmani, Morgan Westlee Lunt and Qing Wang](https://claude.dev/blog/solving-code-review-at-anthropic/), published 2026-10-15
- [How the Claude Code team thinks about verification](https://claude.dev/blog/how-the-claude-code-team-thinks-about-verification/), published 2026-11-16
- [Claude Code docs, reviewing pull requests](https://code.claude.com/docs/en/code-review-pull-requests)
- [Bugbot docs](https://cursor.com/docs/bugbot)
- [Greptile changelog](https://www.greptile.com/changelog), [memory and learning](https://www.greptile.com/docs/how-greptile-works/memory-and-learning)
- [Copilot code review docs](https://docs.github.com/en/copilot/using-github-copilot/code-review/using-copilot-code-review)
- [How to make an agentic loop converge in AI code review](https://dev.to/uss/how-to-make-an-agentic-loop-converge-in-ai-code-review-4i1c), [Agentic code review loop, Robin Wieruch](https://www.robinwieruch.de/agentic-code-review-loop/)
- [Claude Code docs, code review](https://code.claude.com/docs/en/code-review)
- [GitHub docs, about protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches), [OpenSSF SCM best practices, dismiss stale reviews](https://best.openssf.org/SCM-BestPractices/github/repository/dismisses_stale_reviews.html)
- [Letting AI approve pull requests safely, Rewind](https://rewind.com/blog/ai-approve-pull-requests-safely/), [AI agents PR approval guardrails, Augment](https://www.augmentcode.com/guides/ai-agents-pull-request-approval-guardrails), [Automation bias in AI code review, Codacy](https://blog.codacy.com/automation-bias-in-ai-generated-code-review-why-clean-code-still-ships-broken)
- [A practical guide to shipping with Claude Code, Addy Osmani - Claude Code blog](https://claude.dev/blog/the-work-after-you-open-a-pr/), published 2026-11-24
- [How Uber Evals 1 Million Agent Skill Invocations a Month - Uber Engineering](https://x.com/UberEng/status/2125008806249930999), published 2026-11-24
- [GitHub REST docs, pull request reviews](https://docs.github.com/en/rest/pulls/reviews)
- [Claude prompting best practices](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices), read 2026-11-26
- [GitHub docs, automatically merging a pull request](https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/incorporating-changes-from-a-pull-request/automatically-merging-a-pull-request), [CodeRabbit docs, automatic approvals](https://docs.coderabbit.ai/pr-reviews/automatic-approvals), [Copilot code review concepts](https://docs.github.com/en/copilot/concepts/agents/code-review), read 2026-12-21

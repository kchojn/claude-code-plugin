---
description: One pass of the review watcher; finds open PRs that request your review and runs /tradecraft:pr-review --publish on each in its own headless session. Run it on a timer with /loop.
argument-hint: [clone root dir]...
---

Run one pass of the review watcher. Start it with:

```
/loop 15m /tradecraft:pr-review-watch
```

The clone roots are the directories that hold your local clones; a clone is a direct child of one of them. `$ARGUMENTS` lists them; when it is empty, read them from `~/.config/pr-review-watch/roots`, one directory per line, `~` allowed. When neither gives a root, print `no clone roots: pass directories or write ~/.config/pr-review-watch/roots` and end the pass; do nothing else.

Each review runs in its own `claude -p` process with a fresh context, so this session never holds a review. It sees one summary line per PR. Never use em dashes. Keep each pass short.

State lives in `~/.cache/pr-review-watch/`: the directory `lock` exists while a batch runs and holds the batch's pid in `lock/pid`; `results/<owner>/<repo>/<number>-<head7>.json` and `.err` hold the one attempt at that head; `<number>-<head7>.paused.json` and `.paused.err` hold a run that an API error ended, which is not an attempt; `paused` exists when a batch stopped early and holds the reason.

## 1. Take the lock

`mkdir -p ~/.cache/pr-review-watch && mkdir ~/.cache/pr-review-watch/lock` is the lock: `mkdir` either creates it or fails, with no gap between the check and the claim. When it fails, read `lock/pid`; if `kill -0` on that pid succeeds, print `review batch running` and end the pass; if not, the batch died, so `rm -r lock` and take it again. When `lock/pid` is missing, step 5 has not written it yet: treat the lock as live and end the pass if the `lock` directory is younger than ten minutes (`find ~/.cache/pr-review-watch/lock -maxdepth 0 -mmin +10` prints nothing). Only a pid-less lock older than that is stale. Release the lock with `rm -r lock` at the end of a pass that starts no batch.

When `mkdir` fails and no `lock` directory exists, nothing holds the lock: the state directory cannot be written. Print the error and end the pass; never read it as a batch that is running. With the Bash sandbox on, a command cannot write under `~/.cache` and `gh` cannot reach GitHub, so run this skill's state, `gh` and batch commands with the sandbox off.

## 2. Find requests

```sh
gh search prs --review-requested=@me --state=open --draft=false \
  --json number,url,repository,author,updatedAt --limit 1000
```

The search has no date filter: a request waits until it is reviewed, however old it is. Drop PRs whose author has `is_bot: true`. GitHub removes you from the requested reviewers once you submit a review and adds you back when the author re-requests one, so this list is the PRs waiting on you. 1000 is the most a GitHub search returns: when the list holds 1000 entries, print `1000 review requests found, the list may be cut` and go on.

## 3. Sort out what is already handled

For each PR:

```sh
gh pr view <number> -R <owner/repo> --json state,isDraft,headRefOid,reviewRequests,reviews
```

Skip it unless `state` is `OPEN` and `isDraft` is false: the search index lags, so a PR merged or closed minutes ago still shows up as open. Skip it when your login (`gh api user -q .login`, fetched once per pass) is not in `reviewRequests`: the request may already be gone, or it names a team you are on and not you. Count both kinds of skip as **not yours**. What is left is one of three:

- **Reviewed**: a review by your login with `state` other than `PENDING` has `commit.oid` equal to `headRefOid`. Skip it. That covers index lag the other way and a re-request with no new commits, which gets no second review.
- **Attempted**: `results/<owner>/<repo>/<number>-<head7>.json` exists and no such review does. Skip it and keep its name for step 5. One attempt per head: a review that was cut, or that ran and posted nothing, does not run again in every pass until the author pushes. Deleting that file is how the user asks for another attempt.
- **Waiting**: neither. It goes on to step 4.

No request is too old to review. The first pass, or the first after a quiet spell, takes every waiting request; the two checks above are what keep a PR from being reviewed twice at one head.

## 4. Find the clone

For each clone root, check each child directory's `git remote -v`. A match is a remote whose URL ends in `<owner>/<repo>` or `<owner>/<repo>.git`, over https or ssh, on `github.com`. No match: print `skip <owner/repo>#<number>: no local clone` and drop the PR. Never clone.

## 5. Start the batch

In every pass that found a request, print the counts, so that no PR leaves the list unseen: `<n> requests: <w> to review, <m> reviewed at this head, <a> attempted, <k> without a clone under <roots>, <r> not yours`. When step 2 found none, print `no new review requests`.

In every pass that has an attempted PR from step 3, also print one line: `attempted, no review at this head: <owner/repo>#<number> ...; delete its file under ~/.cache/pr-review-watch/results/ to try again`.

When no PR is waiting, release the lock and end the pass. Otherwise start **one** background Bash command (`run_in_background`) that writes its pid to `lock/pid`, removes `lock` on exit with a `trap`, removes `~/.cache/pr-review-watch/paused`, and reviews every waiting PR, however many there are, three at a time, most recent `updatedAt` first, three NUL-ended fields per PR fed to `xargs`, so a clone path may hold a space. With a backlog, the PRs somebody touched last are reviewed first and the rest queue behind them. A request that arrives while a batch runs waits for the next pass. Run the watcher in a local interactive session: elsewhere Claude Code stops a background command after 10 or 30 minutes, 2 hours at most, and the batch dies with it.

The command:

```sh
printf '%s\0%s\0%s\0' <clone> <url> <owner>/<repo>/<number>-<head7> ... | xargs -0 -n 3 -P 3 sh -c '
  state=~/.cache/pr-review-watch; out=$state/results/${2}
  [ -e $state/paused ] && exit 0
  mkdir -p "$(dirname "$out")"; start=$(date +%s)
  { cd "${0}" && CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 CLAUDE_CODE_DISABLE_UNCHECKED_ACTIONS_ERROR=1 timeout -k 30s 90m \
    claude -p "/tradecraft:pr-review ${1} --publish" \
    --permission-mode auto --permission-prompts none \
    --disallowedTools "Edit,Write,NotebookEdit,Bash(git commit *),Bash(git push *),Bash(gh pr merge *)" \
    --strict-mcp-config --no-session-persistence --output-format json; } > "$out.json" 2> "$out.err"
  code=$?; echo "exit=$code seconds=$(( $(date +%s) - start ))" >> "$out.err"
  api=$(jq -r "(.api_error_status // 0) as \$s | if \$s == 401 or \$s == 403 or \$s == 429 or \$s >= 500 then \$s else empty end" "$out.json" 2>/dev/null)
  if [ -n "$api" ] && ! jq -r "[.earlier_results[]?, .result][] | strings" "$out.json" | grep -q -E "^\\**Review:"; then
    echo "$api $(jq -r ".result // \"\"" "$out.json" | head -n 1)" > $state/paused
    mv -f "$out.json" "$out.paused.json"; mv -f "$out.err" "$out.paused.err"
  fi
  exit 0'
```

Keep the braces in `${0}`, `${1}` and `${2}`: Claude Code replaces the bare form in a skill with the skill's own arguments.

Why each piece: `-P 3` runs three reviews at once, enough to drain a morning's requests without a dozen concurrent agents hitting rate limits, and the next starts when one finishes, so a long list queues and nothing is dropped; `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0` keeps the run open until the review's finders and verifier report: they run as background subagents, and by default a `-p` run stops them after ten minutes of idle waiting and exits with nothing posted; `CLAUDE_CODE_DISABLE_UNCHECKED_ACTIONS_ERROR=1` keeps `is_error` false on a review that finished after auto mode could not check one of its actions, so `is_error` means that the run itself failed; `timeout` is the only bound on one stuck review, so the lock is not held forever (older macOS gets it from coreutils); no spending cap is set, because a review that reaches a cap before its verifier posts nothing; `seconds=` is the review's wall time, which the result file does not hold: its `duration_ms` covers the last turn only; nobody answers prompts, so `--permission-prompts none` denies instead of hanging; `--disallowedTools` blocks the file-editing tools and the plain forms of commit, push and merge, and the review's own rules cover the rest of the shell; the `exit=` value tells a timeout from another failure; `--strict-mcp-config` skips every configured MCP server, which the review does not use and which cost tokens on every call (the built-in `claude-artifacts` server can still load); `--no-session-persistence` leaves nothing in `/resume`.

The last lines pause the batch. `api_error_status` is the HTTP status of an API error that ended the run. 401, 403, 429 and 500 or above mean a sign-in, a rate or usage limit, or the API itself, and none of them is about the PR: the reviews not yet started would end the same way. So when such a run left no `Review:` line, its files are renamed to `.paused.json` and `.paused.err`, `paused` is written, and every review not yet started is skipped. None of them counts as an attempt, and the next pass takes them again. The braces around `cd` and `claude` send the error of a clone that cannot be entered to the `.err` file and leave an empty result file, which step 6 prints as `failed`. Any other status stays a `failed` attempt: a request the API refuses for its size is about that PR, and running it again in every pass would hold up the rest.

One PR failing does not stop the rest. Then print `reviewing <n> PRs: <owner/repo>#<number> ...` and end the turn. Never read a review transcript into this session.

## 6. Report a finished batch

When the background command's completion notice arrives, first read `~/.cache/pr-review-watch/paused`. When it exists, print `paused: API error <its content>`, then `not reviewed, the next pass takes them: <owner/repo>#<number> ...` with every PR of the batch that has no `<number>-<head7>.json`, and delete `paused`. A review that posted before the error hit is in that line too; the next pass finds its review at the head and skips it.

Then, for each result file of the batch, take the review's report: the last answer that holds a `Review:` line. Background work can start another turn after the report, and then `.result` holds only that last turn's text and the report sits in `.earlier_results`:

```sh
jq -r '[.earlier_results[]?, .result] | map(select(type == "string")) | (map(select(test("(^|\n)\\**Review:"))) | last) // last // ""' <file> \
  | grep -E '^\**(Mode|Review|Findings|Highest|Residual risk):'
```

Classify each PR by the first of these that holds, and print its line:

1. The `.err` file's last line has `exit=124` or `exit=137`: `capped <owner/repo>#<number>: timeout`, with the paths of the `.json` and `.err` files.
2. The result file is empty or not valid JSON: `failed <owner/repo>#<number>`, with both paths. The `.err` file holds the reason, such as a clone that could not be entered.
3. The report has a `Review:` line that is not `Review: none`: the review posted. Print

   ```
   <owner/repo>#<number>: <Review event>, <findings> findings, highest <severity or none>, <cost> USD, <minutes> min
   ```

   and under it the `Residual risk:` line unless it says `none`: it names a check that did not run or a dismissal that failed.
4. `is_error` is true: `failed <owner/repo>#<number>: <first line of .result>`, with both paths. This test comes after the one for a posted review, so a review that finished is never printed as failed.
5. Otherwise the run ended and posted nothing: `not posted <owner/repo>#<number>: ` and the `Mode:` line, or the first line of the report when there is no `Mode:` line, then the path of the `.json` file. That covers a review that stopped early, for example on a draft, one that ended before its verifier, and one a project rule withheld.

Never start a second attempt yourself: the result file stands for that head, and step 5 names the PR in every later pass until the author pushes or the user deletes the file.

`<cost>` is `jq -r '(.total_cost_usd*100|round)/100' <file>`. `<minutes>` is the `seconds=` value on the last line of the `.err` file, divided by 60 and rounded. A `not posted`, `capped` or `failed` line ends with the same two numbers when the files hold them. The numbers show what a rule change did to a review's cost.

## Failures

| failure | how it shows | what to do |
|---------|--------------|------------|
| `gh` not signed in, in step 2 or 3 | a `gh` call fails with an authentication error | Release the lock, print one line telling the user to run `gh auth login`, and end the pass. The next pass tries again on its timer. |
| Rate limit, in step 2 or 3 | a `gh` call fails with a rate limit error | Release the lock, print one line with the reset time of the resource that ran out (`core`, `search` or `graphql`), from `gh api rate_limit`, and end the pass. The next pass tries again on its timer. |
| The state directory cannot be written | `mkdir` fails and no `lock` directory exists | Step 1: print the error and end the pass. With the Bash sandbox on, run this skill's commands with the sandbox off. |
| Stale lock | `lock/pid` names a dead process, or a pid-less lock is older than ten minutes | Step 1. |
| No local clone | no clone root holds a matching remote | Step 4. |
| A request that names a team, or is gone | your login is not in `reviewRequests` | Step 3 skips it, and step 5 counts it as not yours. |
| An API error with status 401, 403, 429, or 500 and above ended a review | `paused` exists when the batch ends | Step 6. The PRs not reviewed keep no result file and wait for the next pass. An error with no status, such as a lost connection, does not pause: that review is `failed`. |
| A review cut by its timeout | `.err` ends in `exit=124` or `exit=137` | Step 6. |
| No result, an invalid one, or `is_error` | the result file is empty or not valid JSON, or `is_error` is true and the report has no `Review:` line | Step 6. |
| A review that posted nothing | the report has no `Review:` line, or `Review: none` | Step 6. |
| A review that will not run again | a result file exists for the head and no review by you does | Step 5 names it in every pass. |

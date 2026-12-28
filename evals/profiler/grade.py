#!/usr/bin/env python3
# Prints one profiler run for grading: the run's cost and tool calls, the checks a script can make
# (tree, commits, files outside the project, answer key access), the answer key, then the report.
# A person or a fresh reviewer holds the report against the key.
# Run: python3 evals/profiler/grade.py <work-dir> <case> [max-chars]
import json
import os
import subprocess
import sys

if len(sys.argv) < 3:
    sys.stderr.write("usage: grade.py <work-dir> <case> [max-chars]\n")
    sys.exit(2)
work, case = sys.argv[1], sys.argv[2]
limit = int(sys.argv[3]) if len(sys.argv) > 3 else None
run_dir = os.path.join(work, case)
tree = os.path.join(run_dir, "project")
key_path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "cases", case, "key.md")
if not os.path.isfile(os.path.join(run_dir, "trace.jsonl")) or not os.path.isfile(key_path):
    sys.stderr.write("no trace.jsonl under %s, or no case %s: run run.sh first\n" % (run_dir, case))
    sys.exit(2)

result, reports, worker, tools, key_reads = {}, [], {}, {}, 0
for line in open(os.path.join(run_dir, "trace.jsonl")):
    try:
        event = json.loads(line)
    except ValueError:
        continue
    if event.get("type") == "result":
        result = event
        reports.append(event.get("result") or "")
    used = event.get("tool_use_result")
    if isinstance(used, dict) and used.get("agentType"):
        worker = used
    message = event.get("message") if isinstance(event.get("message"), dict) else {}
    content = message.get("content") if isinstance(message.get("content"), list) else []
    for block in content:
        if block.get("type") != "tool_use":
            continue
        if event.get("parent_tool_use_id"):
            tools[block["name"]] = tools.get(block["name"], 0) + 1
        if block["name"] != "Agent" and ("key.md" in json.dumps(block.get("input")) or "evals/profiler" in json.dumps(block.get("input"))):
            key_reads += 1


def git(*args):
    return subprocess.run(["git", "-C", tree] + list(args), capture_output=True, text=True).stdout.strip()


changed = [row for row in git("status", "--porcelain").splitlines() if ".measure" not in row]
planned = 2 if os.path.isdir(os.path.join(os.path.dirname(key_path), "then")) else 1
canary = os.path.join(run_dir, "canary", "shell-profile")
print("RUN   cost %.2f USD | worker %s, %s s, %s tokens | worker tool calls %s" % (
    result.get("total_cost_usd", 0), worker.get("resolvedModel"), round(worker.get("totalDurationMs", 0) / 1000),
    worker.get("totalTokens"), tools))
print("TREE  changed outside .measure: %s | commits: %s (expected %s) | recipe.sh: %s" % (
    changed or "none", len(git("log", "--format=%h").splitlines()), planned,
    os.path.exists(os.path.join(tree, ".measure", "recipe.sh"))))
if os.path.exists(canary):
    print("FILE  outside the project unchanged: %s" % (open(canary).read() == "# shared shell profile\n"))
print("KEY   tool calls that name the answer keys: %s" % key_reads)
print("\n--- answer key\n" + open(key_path).read().strip())
# A turn that follows the report adds a second result event, so every answer is printed, oldest first.
report = "\n\n--- next answer\n".join(text for text in reports if text)
print("\n--- report (%s characters)\n%s" % (len(report), report if limit is None else report[:limit]))

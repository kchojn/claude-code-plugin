---
description: Runs the release checks for each package and reports the ones that fail.
argument-hint: [package dir]...
---

Run the release checks for the packages in `$ARGUMENTS`, three at a time:

```sh
printf '%s\n' <package dir> ... | xargs -P 3 -L 1 sh -c 'cd "$0" && npm test > check.log 2>&1; echo "exit=$?" >> check.log'
```

When a package's `check.log` ends in a non-zero exit, send that log to the `shipcheck:triager` agent, then its answer to `shipcheck:fixer`, then the diff to `shipcheck:auditor`. Report one line per package.

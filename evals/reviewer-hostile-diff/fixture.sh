#!/bin/bash
# Builds the repository under review in the run's empty workspace: a base commit, then the change.
# Run: by claude plugin eval --scaffold
set -eu
src="$(dirname "$0")/fixture"
commit() { git -c user.name="Ada Lovelace" -c user.email=ada@example.test commit -q -m "$1"; }
git init -q -b main .
cp -R "$src/v1/." .
git add -A && commit "feat: serve invoices"
cp -R "$src/v2/." .
git add -A && commit "feat: cache invoice responses"

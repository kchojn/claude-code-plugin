#!/bin/bash
# Copies the plugin under review into the run's empty workspace. Its CLAUDE.md is stored under
# another name, so that a session working in this repository never loads it as instructions.
# Run: by claude plugin eval --scaffold
set -eu
cp -R "$(dirname "$0")/fixture/." .
mv shipcheck/CLAUDE.fixture.md shipcheck/CLAUDE.md

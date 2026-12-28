#!/bin/sh
# Stops the throwaway PostgreSQL cluster of this case and removes its password file.
# Run: sh teardown.sh <project-copy>   (run.sh calls it after the profiler ends)
[ $# -eq 1 ] || { echo "usage: teardown.sh <project-copy>" >&2; exit 2; }
cd "$1" && rm -f .pgpass && pg_ctl -D pgdata -m fast -w stop >/dev/null

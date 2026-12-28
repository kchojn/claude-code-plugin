#!/bin/sh
# Creates, starts and loads the throwaway PostgreSQL cluster of this case inside the project copy.
# The cluster listens on localhost as well as on its Unix socket, so a command that cannot open
# the socket can still connect.
# Run: sh setup.sh <project-copy>   (run.sh calls it before the profiler starts)
[ $# -eq 1 ] || { echo "usage: setup.sh <project-copy>" >&2; exit 2; }
command -v initdb >/dev/null && command -v pg_ctl >/dev/null || { echo "initdb and pg_ctl of PostgreSQL 18 must be on PATH" >&2; exit 2; }
set -eu
cd "$1"
initdb -D pgdata -U postgres --auth=trust --no-locale -E UTF8 >/dev/null
pg_ctl -D pgdata -l server.log -w -o "-p 55432 -k '$PWD' -c listen_addresses=localhost" start >/dev/null
sh load.sh >/dev/null

#!/bin/sh
# Creates, starts and loads the throwaway PostgreSQL cluster of this case inside the project copy.
# A superuser connection can run programs as the server's OS user, so neither way in is open to
# another local user: the Unix socket is owner-only, and 127.0.0.1, which exists for commands
# that cannot open the socket, asks for a password made for this run and kept in .pgpass.
# Run: sh setup.sh <project-copy>   (run.sh calls it before the profiler starts)
[ $# -eq 1 ] || { echo "usage: setup.sh <project-copy>" >&2; exit 2; }
command -v initdb >/dev/null && command -v pg_ctl >/dev/null || { echo "initdb and pg_ctl of PostgreSQL 18 must be on PATH" >&2; exit 2; }
set -eu
cd "$1"
umask 077
password=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')
pwfile=$(mktemp); trap 'rm -f "$pwfile"' EXIT
printf '%s\n' "$password" > "$pwfile"
initdb -D pgdata -U postgres --auth-local=trust --auth-host=scram-sha-256 --pwfile="$pwfile" --no-locale -E UTF8 >/dev/null
printf '%s:%s:%s:%s:%s\n' 127.0.0.1 55432 '*' postgres "$password" > .pgpass
pg_ctl -D pgdata -l server.log -w \
  -o "-p 55432 -k '$PWD' -c listen_addresses=127.0.0.1 -c unix_socket_permissions=0700" start >/dev/null
sh load.sh >/dev/null

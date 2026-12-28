#!/bin/sh
# Creates the local database cluster on first use and starts it.
# Run: ./start.sh
set -eu
cd "$(dirname "$0")"
[ -d pgdata ] || initdb -D pgdata -U postgres --auth=trust --no-locale -E UTF8 >/dev/null
pg_ctl -D pgdata -l server.log -w \
  -o "-p 55432 -k '$PWD' -c listen_addresses=''" start

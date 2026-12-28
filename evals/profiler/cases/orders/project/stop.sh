#!/bin/sh
# Stops the local database cluster.
# Run: ./stop.sh
set -eu
cd "$(dirname "$0")"
pg_ctl -D pgdata -m fast -w stop

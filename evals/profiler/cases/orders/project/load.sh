#!/bin/sh
# Creates the orders table and loads 2,000,000 rows.
# Run: ./load.sh
set -eu
cd "$(dirname "$0")"
psql -h "$PWD" -p 55432 -U postgres -d postgres -v ON_ERROR_STOP=1 -f schema.sql

#!/bin/sh
# Looks up the most recent orders of one customer.
# Run: ./lookup.sh [customer_id]
set -eu
cd "$(dirname "$0")"
psql -h "$PWD" -p 55432 -U postgres -d postgres -v ON_ERROR_STOP=1 \
  -v customer="${1:-4242}" -f lookup.sql

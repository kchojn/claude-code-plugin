# orders

A local PostgreSQL 18 database holding orders, and the lookup that the account
page runs.

## Setup

    ./start.sh
    ./load.sh

The cluster lives in `pgdata/`. It listens only on a Unix socket in this folder,
port 55432, and only its owner can open that socket.

## Run the lookup

    ./lookup.sh 4242

For an interactive session:

    psql -h "$PWD" -p 55432 -U postgres -d postgres

## Stop

    ./stop.sh

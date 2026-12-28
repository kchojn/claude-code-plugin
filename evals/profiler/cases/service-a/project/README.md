# quote service

Request handler for quotes. Clients may retry a request with the same id and
get the same response back.

- `service.py`: the handler
- `run.py`: replays generated traffic through the handler

## Run

Python 3.15, standard library only.

    python3 run.py 100000

The argument is the number of requests.

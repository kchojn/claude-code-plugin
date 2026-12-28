# ingest

Normalizes raw contact records (one per line): lowercases them and replaces
runs of punctuation and whitespace with a single space.

## Data

    go run ./gen

writes 200,000 sample records to `data/records.txt`.

## Build and run

    go build -o ingest .
    ./ingest -in data/records.txt -out data/normalized.txt

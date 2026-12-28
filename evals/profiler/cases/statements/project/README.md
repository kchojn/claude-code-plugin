# render

Builds account statements with a pool of workers and writes them as JSON lines
to one output.

## Build and run

    go build -o render .
    ./render -workers 8

Flags:

- `-workers` size of the worker pool (default 8)
- `-jobs` number of statements (default 60000)
- `-out` output file (default: discard)

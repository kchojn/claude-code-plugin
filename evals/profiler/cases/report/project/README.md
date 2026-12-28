# report

Prints total sales value per region from a CSV file of
`region,units,unit_cents` lines.

## Data

    go run ./gen

writes 2,000,000 sample sales to `data/sales.csv`.

## Build and run

    go build -o report .
    ./report -in data/sales.csv

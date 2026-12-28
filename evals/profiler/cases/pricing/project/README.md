# pricing

HTTP service that returns the price of a product from `data/catalog.json`.

Node 26, standard library only.

## Setup

    node generate.ts

## Run

    node server.ts

Then, in another shell:

    curl 'http://127.0.0.1:3000/price?sku=SKU-42'
    node load.ts 500 50

The load script takes the total number of requests and the concurrency. Set
`PORT` for both scripts to use another port.

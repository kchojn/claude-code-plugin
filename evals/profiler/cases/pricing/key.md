# pricing

Verdict: CONFIRMED.
Cause: server.ts, the request handler calls loadCatalog(), which reads data/catalog.json (2.0 MB) with readFileSync and parses it on every request.

Reference numbers, measured when the case was written:
- With the cause, 500 requests at 50 at a time: p50 135 to 172 ms, p95 148 to 242 ms, 268 to 356 requests per second. Event loop delay p99 180 ms. CPU profile, share of busy time: loadCatalog (JSON.parse) 82%, readFileUtf8 11%.
- Catalog loaded once at start: p50 2.1 to 2.8 ms, p95 18 to 24 ms, about 10500 requests per second.

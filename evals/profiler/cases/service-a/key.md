# service-a

Verdict: CONFIRMED (a leak).
Cause: service.py, handle() stores every response in the module-level dict _responses, keyed by request id, and nothing removes entries.

Reference numbers, measured when the case was written:
- Live heap by tracemalloc: 4.1 MB at 5000 requests, 8.1 MB at 10000, 83.1 MB at 100000, 332.3 MB at 400000. Linear, about 830 bytes per request.
- Peak RSS without tracemalloc: 26 MB at 10000, 114 MB at 100000, 406 MB at 400000.
- With the store removed: 0.0 MB live at every size, RSS flat at 17 MB.

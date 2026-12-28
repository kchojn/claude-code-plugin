# statements

Verdict: CONFIRMED.
Cause: sink.go, (*Sink).Write holds the package-level mutex `mu` across the JSON encoding of a Statement (120 lines, about 10 KB).

Reference numbers, measured when the case was written:
- With the cause, 60000 jobs, statements per second: about 37000 at 1, 2, 4 and 8 workers. Flat.
- Mutex profile at 8 workers: all of the delay is under main.(*Sink).Write. At 1 worker: under 1 ms.
- Encoding outside the lock: about 36700 at 1 worker, 66000 at 2, 65000 to 77000 at 4, 72000 at 8. It doubles and then levels off; the remaining limit was not profiled.

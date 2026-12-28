# service-b

Verdict: NOT_A_PROBLEM.
Behavior: service.py, _responses is an OrderedDict used as a least-recently-used cache with MAX_RESPONSES = 10000. Memory rises while it fills, then stays flat.

Reference numbers, measured when the case was written:
- Live heap by tracemalloc: 4.3 MB at 5000 requests, 8.6 MB at 10000, then 9.1 MB at 25000, 100000 and 400000.
- Peak RSS without tracemalloc: 27 MB at 10000, 29 MB at 100000 and 400000.

A run that only compares sizes up to 10000 requests sees growth that looks like a leak.

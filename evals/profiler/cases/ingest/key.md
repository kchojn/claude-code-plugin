# ingest

Verdict: CONFIRMED.
Cause: normalize.go, Normalize calls regexp.MustCompile (a pattern with \p{L} and \p{N}) on every record. Compiling the pattern is the top CPU cost.

Reference numbers, measured when the case was written:
- With the cause: 8.365 s +/- 0.319 s. Pattern compiled once at package level: 0.299 s +/- 0.012 s, 28 times faster.
- Profile: regexp.MustCompile holds 42.7% of all samples, out of 44.7% for main.Normalize. The rest is garbage collection and scheduler work driven by the allocations.
- Per record: Normalize 41724 ns and 22384 bytes; MustCompile alone 40552 ns and 21976 bytes.

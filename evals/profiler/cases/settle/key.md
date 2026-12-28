# settle

Verdict: CONFIRMED.
Cause: src/pricing.rs, settle() passes book.unit_cents.clone() (a Vec<u64> of 8192 entries, 64 KB) to line_total for each of 1,000,000 orders.

Reference numbers, measured when the case was written:
- With the cause: 1.512 s, 1.495 s, 1.358 s.
- Sampled stacks: _platform_memmove on top in 640 samples, mach_absolute_time in 63, nothing else in 5 or more.
- Passing a slice in place of the clone: 0.001 s in three runs, the same total of 5538661256 cents.

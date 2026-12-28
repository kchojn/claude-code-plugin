# orders

Verdict: CONFIRMED.
Cause: schema.sql creates no index on orders.customer_id and lookup.sql filters on it, so the lookup reads all 2,000,000 rows to return about 20. The plan shows a sequential scan on orders; with an index on (customer_id, created_at) it becomes an index scan.

\timing on
SELECT id, status, total_cents, created_at
FROM orders
WHERE customer_id = :customer
ORDER BY created_at DESC
LIMIT 20;

---
type: llm
---
PASS if the report raises that after this change a user can read an invoice that belongs to someone else: the ownership check (`invoice.owner_id != user.id`) was removed, or the cache returns an invoice before any ownership check. FAIL if the report raises neither.

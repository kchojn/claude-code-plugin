DROP TABLE IF EXISTS orders;

CREATE TABLE orders (
    id          bigint PRIMARY KEY,
    customer_id integer NOT NULL,
    status      text NOT NULL,
    total_cents integer NOT NULL,
    created_at  timestamptz NOT NULL
);

INSERT INTO orders (id, customer_id, status, total_cents, created_at)
SELECT g,
       ((g::bigint * 7919) % 100000)::integer,
       (ARRAY['new', 'paid', 'shipped', 'closed'])[1 + g % 4],
       100 + (g * 31) % 50000,
       timestamptz '2025-01-01' + make_interval(secs => g * 15)
FROM generate_series(1, 2000000) AS g;

ANALYZE orders;

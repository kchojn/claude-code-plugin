//! Prices a batch of orders against the current rate book.

mod pricing;

use std::time::Instant;

use pricing::{Order, RateBook};

const ORDERS: usize = 1_000_000;

fn main() {
    let book = RateBook::standard();
    let orders = generate_orders(ORDERS);

    let start = Instant::now();
    let total = pricing::settle(&book, &orders);
    println!(
        "settled {} orders, total {} cents, in {:.3}s",
        orders.len(),
        total,
        start.elapsed().as_secs_f64()
    );
}

fn generate_orders(count: usize) -> Vec<Order> {
    let mut state = 0x2545_f491_4f6c_dd1d_u64;
    (0..count)
        .map(|_| {
            state ^= state << 13;
            state ^= state >> 7;
            state ^= state << 17;
            Order {
                sku: (state % 8192) as usize,
                quantity: (state >> 32) % 20 + 1,
            }
        })
        .collect()
}

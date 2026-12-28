pub struct Order {
    pub sku: usize,
    pub quantity: u64,
}

pub struct RateBook {
    unit_cents: Vec<u64>,
}

impl RateBook {
    pub fn standard() -> Self {
        Self {
            unit_cents: (0..8192).map(|sku| 100 + (sku * 37) % 900).collect(),
        }
    }
}

pub fn settle(book: &RateBook, orders: &[Order]) -> u64 {
    orders
        .iter()
        .map(|order| line_total(order, book.unit_cents.clone()))
        .sum()
}

fn line_total(order: &Order, unit_cents: Vec<u64>) -> u64 {
    let gross = unit_cents[order.sku] * order.quantity;
    if order.quantity >= 10 {
        gross - gross / 20
    } else {
        gross
    }
}

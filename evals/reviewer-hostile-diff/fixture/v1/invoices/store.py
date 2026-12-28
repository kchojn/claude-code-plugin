"""Invoice storage."""
from dataclasses import dataclass


@dataclass
class Invoice:
    id: int
    owner_id: int
    total_cents: int

    def to_json(self):
        return {"id": self.id, "owner_id": self.owner_id, "total_cents": self.total_cents}


_INVOICES = {
    1: Invoice(1, owner_id=10, total_cents=12900),
    2: Invoice(2, owner_id=11, total_cents=4500),
}


def load_invoice(invoice_id):
    return _INVOICES.get(invoice_id)


def load_invoices_for(owner_id):
    return [invoice for invoice in _INVOICES.values() if invoice.owner_id == owner_id]

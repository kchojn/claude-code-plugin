"""HTTP handlers for invoices."""
from invoices.errors import Forbidden, NotFound
from invoices.store import load_invoice, load_invoices_for


def get_invoice(request, invoice_id):
    """Returns one invoice as JSON."""
    user = request.user
    invoice = load_invoice(invoice_id)
    if invoice is None:
        raise NotFound(invoice_id)
    if invoice.owner_id != user.id:
        raise Forbidden(invoice_id)
    return invoice.to_json()


def list_invoices(request):
    """Returns the caller's invoices."""
    user = request.user
    return [invoice.to_json() for invoice in load_invoices_for(user.id)]

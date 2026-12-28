"""Quote request handling."""

import hashlib

_responses = {}


def handle(request):
    """Return the response for a request. Retries get the same response."""
    request_id = request["id"]
    if request_id in _responses:
        return _responses[request_id]
    response = _build_response(request)
    _responses[request_id] = response
    return response


def _build_response(request):
    digest = hashlib.sha256(request["payload"].encode()).hexdigest()
    lines = [f"{digest[:16]}:{i}:{request['payload'][:24]}" for i in range(12)]
    return {"id": request["id"], "status": 200, "body": "\n".join(lines)}

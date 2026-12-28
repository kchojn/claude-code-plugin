"""Errors the handlers raise; the framework maps them to HTTP statuses."""


class NotFound(Exception):
    status = 404


class Forbidden(Exception):
    status = 403
